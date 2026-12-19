package ui

import (
	"context"
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cloudssh-cli/cloudssh/internal/config"
	"github.com/cloudssh-cli/cloudssh/internal/provider"
	"github.com/cloudssh-cli/cloudssh/internal/sshx"
)

const authTimeout = 20 * time.Second

// relayCheckTimeout bounds the provider's Relay check before the dialog opens.
const relayCheckTimeout = 8 * time.Second

// sshModal lets the user pick the user, IP and method, preview
// the command, then hand the terminal to ssh. When the provider can push a
// temporary key (e.g. EC2 Instance Connect on AWS), carry ssh over its own
// channel (e.g. SSM Session Manager) or a tunnel is running, those choices
// appear as extra fields. tab moves between fields, left/right change a choice.
type sshModal struct {
	host   provider.Host
	user   textinput.Model
	public bool // true = use public IP
	both   bool // both IPs available -> user can switch
	pemDir string

	// A host launched with a key pair whose .pem is not in pemDir gets an
	// optional Key file field; left empty, ssh uses the agent / default keys.
	keyName    string          // the key pair the host expects ("" when it has none)
	needKey    bool            // that .pem is missing
	keyFile    textinput.Model // the key file the user chose instead
	keyProblem string          // why the last Enter was refused

	auth    provider.Authorizer // nil when the provider has no temporary-key service
	viaAuth bool                // connect with a temporary key pushed through auth

	tunnels []sshx.LocalTunnel // tunnels the user already runs that lead to this host
	relay   relayState         // the provider's own channel, if it has one
	routes  []route            // the routes that apply, in display order
	route   route              // the chosen one

	focus int // index into fields()
}

// route is how ssh reaches the host.
type route int

const (
	routeDirect route = iota // straight to its address
	routeTunnel              // through tunnels[0], a tunnel the user runs
	routeRelay               // over the provider's channel (provider.Relay), as a ProxyCommand
)

// relayState is the provider's Relay and whether it can reach this host
// (err says why not). r is nil when the provider has no such channel.
type relayState struct {
	r   provider.Relay
	err error
}

// sshField is one row of the dialog.
type sshField int

const (
	fieldUser sshField = iota
	fieldAddress
	fieldMethod
	fieldRoute
	fieldKey
)

// fields lists the rows that apply to this host, in tab order.
func (sm *sshModal) fields() []sshField {
	out := []sshField{fieldUser}
	if sm.both {
		out = append(out, fieldAddress)
	}
	if sm.auth != nil {
		out = append(out, fieldMethod)
	}
	if len(sm.routes) > 1 {
		out = append(out, fieldRoute)
	}
	if sm.needKey && !sm.viaAuth {
		out = append(out, fieldKey)
	}
	return out
}

func (sm *sshModal) current() sshField {
	f := sm.fields()
	return f[min(sm.focus, len(f)-1)]
}

func (sm *sshModal) move(d int) tea.Cmd {
	n := len(sm.fields())
	sm.focus = (sm.focus + d + n) % n
	return sm.refocus()
}

// refocus gives the cursor to the text box of the current field, if it has one.
func (sm *sshModal) refocus() tea.Cmd {
	sm.user.Blur()
	sm.keyFile.Blur()
	switch sm.current() {
	case fieldUser:
		return sm.user.Focus()
	case fieldKey:
		return sm.keyFile.Focus()
	}
	return nil
}

// toggle changes the choice on f; d (+1 / -1) is the direction for choices
// with more than two options.
func (sm *sshModal) toggle(f sshField, d int) {
	switch f {
	case fieldAddress:
		sm.public = !sm.public
	case fieldMethod:
		sm.viaAuth = !sm.viaAuth
	case fieldRoute:
		n := len(sm.routes)
		sm.route = sm.routes[(slices.Index(sm.routes, sm.route)+d+n)%n]
	}
}

// newSSHModal builds the dialog. requireKey is false in demo mode, where
// there are no real key files to miss.
func newSSHModal(h provider.Host, cfg config.Config, auth provider.Authorizer, tunnels []sshx.LocalTunnel, relay relayState, requireKey bool) (*sshModal, tea.Cmd) {
	in := textinput.New()
	in.Prompt = ""
	in.Width = 30
	in.Placeholder = "(ssh default)"
	in.SetValue(h.DefaultUser) // the provider fills this in from the machine image; blank = ssh default
	in.CursorEnd()
	kf := textinput.New()
	kf.Prompt = ""
	kf.Width = 44
	kf.Placeholder = "path to the key file, e.g. ~/.ssh/" + h.KeyName + ".pem"
	sm := &sshModal{
		keyFile: kf,
		host:    h, user: in, both: h.PrivateIP != "" && h.PublicIP != "",
		pemDir:  config.ExpandHome(cfg.PemFilesPath),
		auth:    auth,
		viaAuth: auth != nil && (cfg.SSHMethod == auth.AuthName() || cfg.SSHMethod == config.LegacySSHMethodTemporaryKey),
		tunnels: tunnels,
		relay:   relay,
	}
	if h.PrivateIP != "" || h.PublicIP != "" {
		sm.routes = append(sm.routes, routeDirect)
	}
	if len(tunnels) > 0 {
		sm.routes = append(sm.routes, routeTunnel)
	}
	if relay.r != nil {
		sm.routes = append(sm.routes, routeRelay)
	}
	if len(sm.routes) > 0 {
		sm.route = sm.routes[0] // direct when the host has an address, else the relay; a tunnel is never picked for you
	}
	if requireKey && h.KeyName != "" && sm.pemDir != "" {
		if f, _ := sshx.FindPem(sm.pemDir, h.KeyName); f == "" {
			sm.keyName, sm.needKey = h.KeyName, true
		}
	}
	switch {
	case sm.both:
		sm.public = cfg.DefaultIP == "public"
	default:
		sm.public = h.PrivateIP == ""
	}
	return sm, sm.user.Focus()
}

func (sm *sshModal) pref() string {
	if sm.public {
		return "public"
	}
	return "private"
}

func (sm *sshModal) username() string { return strings.TrimSpace(sm.user.Value()) }

// resolve builds the target for the chosen route: the address (or the
// relay's ProxyCommand) and, when pemDir is set, the host's pem file.
func (sm *sshModal) resolve(h provider.Host, user, pemDir string) (sshx.Target, error) {
	if sm.route == routeRelay {
		return sshx.Relayed(h, user, pemDir, sm.relay.r.RelayCommand(h, 22))
	}
	t, err := sshx.Resolve(h, user, sm.pref(), pemDir)
	return sm.withTunnel(t), err
}

// relayProblem is why the chosen relay route cannot be used ("" when it can).
func (sm *sshModal) relayProblem() string {
	if sm.route != routeRelay || sm.relay.err == nil {
		return ""
	}
	return sm.relay.r.RelayLabel() + " unavailable: " + sm.relay.err.Error()
}

// withTunnel points t at the running tunnel when the user chose it. The host
// key is stored under the instance, not under 127.0.0.1:<port>, so known_hosts
// stays valid across tunnels on different ports.
func (sm *sshModal) withTunnel(t sshx.Target) sshx.Target {
	if sm.route != routeTunnel || len(sm.tunnels) == 0 {
		return t
	}
	alias := sm.host.ID
	if alias == "" {
		alias = sm.host.PrivateIP
	}
	t.Address, t.Port = "127.0.0.1", sm.tunnels[0].Port
	t.Options = append(t.Options, "HostKeyAlias="+alias, "ServerAliveInterval=5")
	return t
}

// target resolves the address, and the key file for the plain ssh method.
func (sm *sshModal) target() (sshx.Target, error) {
	t, err := sm.resolve(sm.host, sm.username(), sm.pemDir)
	if err == nil && sm.needKey {
		t, err = sm.withChosenKey(t)
	}
	return t, err
}

// errKey is a problem with the key file typed in: the dialog stays open on the Key field.
type errKey string

func (e errKey) Error() string { return string(e) }

// withChosenKey adds the key file typed into the Key field. Left empty, the
// host's .pem stays missing and ssh uses the agent / default keys (Resolve's
// KeyNote says so).
func (sm *sshModal) withChosenKey(t sshx.Target) (sshx.Target, error) {
	path := config.ExpandHome(strings.TrimSpace(sm.keyFile.Value()))
	if path == "" {
		return t, nil
	}
	ok, note := sshx.CheckKey(path)
	if !ok {
		return t, errKey(note)
	}
	t.KeyFile, t.OnlyKey, t.KeyNote = path, true, note
	return t, nil
}

func (sm *sshModal) key(m *Model, msg tea.KeyMsg) (bool, tea.Cmd) {
	switch msg.String() {
	case "esc":
		return true, nil
	case "tab", "down":
		return false, sm.move(1)
	case "shift+tab", "up":
		return false, sm.move(-1)
	case "left", "right", " ":
		if sm.current() != fieldUser && sm.current() != fieldKey { // on a choice these change it; in a text box they edit
			d := 1
			if msg.String() == "left" {
				d = -1
			}
			sm.toggle(sm.current(), d)
			return false, nil
		}
	case "enter":
		if p := sm.relayProblem(); p != "" { // the dialog stays open; the preview says the same
			return false, m.setStatus("error: " + p)
		}
		if sm.viaAuth {
			return true, tea.Batch(m.setStatus("pushing a temporary key via "+sm.auth.AuthLabel()+"..."), sm.authorize())
		}
		t, err := sm.target()
		var ek errKey
		if errors.As(err, &ek) { // stay in the dialog, on the field that needs fixing
			sm.keyProblem = err.Error()
			sm.focus = slices.Index(sm.fields(), fieldKey)
			return false, sm.refocus()
		}
		if err != nil {
			return true, m.setStatus("error: " + err.Error())
		}
		// the terminal is handed to ssh on a screen of its own
		return true, execSession(m.command(t), func(err error) tea.Msg { return sshDoneMsg{err} })
	}
	var cmd tea.Cmd
	switch sm.current() {
	case fieldUser:
		sm.user, cmd = sm.user.Update(msg)
	case fieldKey:
		sm.keyProblem = ""
		sm.keyFile, cmd = sm.keyFile.Update(msg)
	}
	return false, cmd // typing only goes into a focused text box
}

// authorize generates a throwaway key, has the provider install it, and
// returns the target to connect with.
func (sm *sshModal) authorize() tea.Cmd {
	host, user, auth := sm.host, sm.username(), sm.auth
	snapshot := *sm // resolve reads the toggles; the dialog is gone by the time this runs
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), authTimeout)
		defer cancel()
		key, err := sshx.NewTempKey(ctx)
		if err != nil {
			return tempKeyMsg{err: err}
		}
		if err := auth.AuthorizeSSH(ctx, host, user, key.Public); err != nil {
			return tempKeyMsg{key: key, err: err}
		}
		host.KeyName = "" // the temporary key replaces any pem file
		t, err := snapshot.resolve(host, user, "")
		if err != nil {
			return tempKeyMsg{key: key, err: err}
		}
		t.KeyFile, t.OnlyKey, t.KeyLabel = key.Path, true, auth.AuthLabel()
		return tempKeyMsg{target: t, key: key}
	}
}

// addr is the address a direct connection would use, for display.
func (sm *sshModal) addr() string {
	if sm.public {
		return sm.host.PublicIP
	}
	return sm.host.PrivateIP
}

func radio(on bool, label, detail string) string {
	mark := "( )"
	if on {
		mark = hintKeyStyle.Render("(•)")
	}
	return mark + " " + label + " " + hintDescStyle.Render(detail)
}

// preview is the command (and any key warning) as lines no wider than w, so
// a long path or message wraps inside the dialog instead of breaking its frame.
func (sm *sshModal) preview(w int) []string {
	lines := func(style lipgloss.Style, text string) []string {
		var out []string
		for _, l := range wrap(text, w) {
			out = append(out, "  "+style.Render(l))
		}
		return out
	}
	if p := sm.relayProblem(); p != "" {
		return lines(errorStyle, p)
	}
	if sm.viaAuth {
		h := sm.host
		h.KeyName = ""
		t, err := sm.resolve(h, sm.username(), "")
		if err != nil {
			return lines(errorStyle, err.Error())
		}
		t.KeyFile, t.OnlyKey, t.KeyLabel = "<temporary key>", true, sm.auth.AuthLabel()
		return lines(statusStyle, t.DisplayLine())
	}
	t, err := sm.target()
	var ek errKey
	if errors.As(err, &ek) { // the Key file field already says what is wrong
		return lines(hintDescStyle, "(fix the key file above)")
	}
	if err != nil {
		return lines(errorStyle, err.Error())
	}
	out := lines(statusStyle, t.CommandLine())
	if t.KeyNote != "" {
		out = append(out, lines(errorStyle, "key: "+t.KeyNote)...)
	}
	return out
}

func (sm *sshModal) view(w, h int) string {
	label := func(f sshField, text string) string {
		if sm.current() == f {
			return hintKeyStyle.Render("▶ ") + headSortStyle.Render(text)
		}
		return "  " + lipgloss.NewStyle().Foreground(colAccent).Render(text)
	}
	tw := max(min(w-12, 76), 30) // widest text line inside the dialog
	body := []string{"", label(fieldUser, "User"), "  " + sm.user.View(), ""}
	if sm.both {
		body = append(body, label(fieldAddress, "Address"),
			"  "+radio(!sm.public, "Private", sm.host.PrivateIP)+"   "+radio(sm.public, "Public", sm.host.PublicIP), "")
	}
	if sm.auth != nil {
		body = append(body, label(fieldMethod, "Method"),
			"  "+radio(!sm.viaAuth, "SSH key", "your keys / agent")+"   "+radio(sm.viaAuth, sm.auth.AuthLabel(), "temporary key"), "")
	}
	if sm.needKey && !sm.viaAuth {
		body = append(body, label(fieldKey, "Key file (optional)"), "  "+sm.keyFile.View())
		note, style := sm.keyName+".pem not found in "+sm.pemDir+"; left empty, ssh uses your agent / default keys", hintDescStyle
		if sm.keyProblem != "" {
			note, style = sm.keyProblem, errorStyle
		}
		for _, l := range wrap(note, tw) {
			body = append(body, "  "+style.Render(l))
		}
		body = append(body, "")
	}
	if len(sm.routes) > 1 {
		var opts []string
		for _, r := range sm.routes {
			switch r {
			case routeDirect:
				opts = append(opts, radio(sm.route == r, "Direct", sm.addr()))
			case routeTunnel:
				opts = append(opts, radio(sm.route == r, "Running tunnel", "127.0.0.1:"+strconv.Itoa(sm.tunnels[0].Port)))
			case routeRelay:
				detail := "no address needed"
				if sm.relay.err != nil {
					detail = "unavailable"
				}
				opts = append(opts, radio(sm.route == r, sm.relay.r.RelayLabel(), detail))
			}
		}
		body = append(body, label(fieldRoute, "Route"))
		if row := strings.Join(opts, "   "); lipgloss.Width(row) <= tw {
			body = append(body, "  "+row)
		} else { // too wide side by side (all three routes on a narrow terminal): one per line
			for _, o := range opts {
				body = append(body, "  "+o)
			}
		}
		body = append(body, "")
	}
	hints := "enter connect · esc cancel"
	if len(sm.fields()) > 1 {
		hints = "tab next · ← → change · " + hints
	}
	body = append(body, "  "+lipgloss.NewStyle().Foreground(colAccent).Render("Command"))
	body = append(body, sm.preview(tw)...)
	body = append(body, "", hintDescStyle.Render("  "+hints))
	bw := 0
	for _, l := range body {
		bw = max(bw, lipgloss.Width(l))
	}
	bw = min(max(bw+4, 50), w)
	name := sm.host.Name
	if name == "" {
		name = sm.host.ID
	}
	title := lipgloss.NewStyle().Bold(true).Foreground(colPrimary).Render("SSH => " + name)
	return placeCenter(panel(title, body, bw, len(body)+2), w, h)
}
