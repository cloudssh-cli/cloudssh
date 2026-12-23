package ui

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/cloudssh-cli/cloudssh/internal/provider"
	"github.com/cloudssh-cli/cloudssh/internal/sshx"
)

// fakeRelayProvider can carry ssh over its own channel.
type fakeRelayProvider struct {
	fakeProvider
	checkErr error
	checked  provider.Host
}

func (*fakeRelayProvider) RelayLabel() string { return "Fake Relay" }
func (f *fakeRelayProvider) RelayCheck(_ context.Context, h provider.Host) error {
	f.checked = h
	return f.checkErr
}
func (*fakeRelayProvider) RelayCommand(h provider.Host, port int) []string {
	return []string{"relay", "--to", h.ID, "--port", strconv.Itoa(port)}
}

func relayModel(t *testing.T, r *fakeRelayProvider) Model {
	t.Helper()
	r.fakeProvider = fakeProvider{res: []provider.Resource{threeRows()}}
	m := sized(New(testCfg(), r), 120, 30)
	return settle(m, m.Init())
}

func TestConnectChecksTheRelayBeforeTheDialogOpens(t *testing.T) {
	r := &fakeRelayProvider{checkErr: errors.New("agent offline")}
	m := relayModel(t, r)
	_, cmd := send(m, key("S"))
	var got resolvedMsg
	for _, msg := range run(cmd) {
		if rm, ok := msg.(resolvedMsg); ok {
			got = rm
		}
	}
	if got.relayErr == nil || got.relayErr.Error() != "agent offline" || r.checked.ID == "" {
		t.Fatalf("relay check not run or not reported: %+v (checked %+v)", got, r.checked)
	}
}

func TestSSHDialogOffersTheRelayAsARoute(t *testing.T) {
	m := relayModel(t, &fakeRelayProvider{})
	m, _ = send(m, resolvedMsg{host: provider.Host{ID: "i-1", PrivateIP: "10.0.0.1", DefaultUser: "ubuntu"}})
	v := m.View()
	for _, want := range []string{"Route", "Direct", "Fake Relay", "no address needed", "ssh ubuntu@10.0.0.1"} {
		if !strings.Contains(v, want) {
			t.Errorf("dialog missing %q:\n%s", want, v)
		}
	}
	m, _ = send(m, key("tab"))                    // User -> Route
	m, _ = send(m, tea.KeyMsg{Type: tea.KeyLeft}) // wraps round to the relay
	if v := m.View(); !strings.Contains(v, "ProxyCommand=relay --to i-1 --port 22") || !strings.Contains(v, "ubuntu@i-1") {
		t.Fatalf("preview should ssh to the host id through the relay:\n%s", v)
	}
	m, cmd := send(m, key("enter"))
	if cmd == nil || m.modal != nil {
		t.Fatalf("enter should start ssh over the relay (cmd=%v modal=%v)", cmd, m.modal)
	}
}

func TestRelayIsTheRouteForAHostWithoutAddress(t *testing.T) {
	m := relayModel(t, &fakeRelayProvider{})
	m, _ = send(m, resolvedMsg{host: provider.Host{ID: "i-2", DefaultUser: "ec2-user"}})
	if m.modal == nil {
		t.Fatalf("a host reachable only through the relay must still open the dialog:\n%s", m.View())
	}
	if v := m.View(); !strings.Contains(v, "ec2-user@i-2") || !strings.Contains(v, "ProxyCommand=") || strings.Contains(v, "Direct") {
		t.Fatalf("expected the relay as the only route:\n%s", v)
	}

	// without a working relay such a host cannot be reached at all, and the status says why
	m = relayModel(t, &fakeRelayProvider{})
	m, _ = send(m, resolvedMsg{host: provider.Host{ID: "i-2"}, relayErr: errors.New("agent offline")})
	if m.modal != nil || !strings.Contains(m.View(), "no reachable IP address; Fake Relay: agent offline") {
		t.Fatalf("expected an error status:\n%s", m.View())
	}
}

func TestUnavailableRelayExplainsItselfAndRefusesToConnect(t *testing.T) {
	m := relayModel(t, &fakeRelayProvider{})
	m, _ = send(m, resolvedMsg{host: provider.Host{ID: "i-1", PrivateIP: "10.0.0.1"}, relayErr: errors.New("plugin not found")})
	if !strings.Contains(m.View(), "unavailable") {
		t.Fatalf("the route should be marked unavailable:\n%s", m.View())
	}
	m, _ = send(m, key("tab"))
	m, _ = send(m, tea.KeyMsg{Type: tea.KeyRight})
	if v := m.View(); !strings.Contains(v, "Fake Relay unavailable: plugin not found") {
		t.Fatalf("preview should give the reason:\n%s", v)
	}
	m, _ = send(m, key("enter"))
	if m.modal == nil {
		t.Fatal("enter must not connect over an unavailable relay")
	}
	m, _ = send(m, tea.KeyMsg{Type: tea.KeyRight}) // back to Direct
	if _, cmd := send(m, key("enter")); cmd == nil {
		t.Fatal("direct must still connect")
	}
}

func TestAllThreeRoutesFitANarrowDialog(t *testing.T) {
	m := relayModel(t, &fakeRelayProvider{})
	m = sized(m, 80, 24)
	m, _ = send(m, resolvedMsg{
		host:    provider.Host{ID: "i-1", PrivateIP: "10.0.0.1"},
		tunnels: []sshx.LocalTunnel{{Port: 2222, RemotePort: 22, InstanceID: "i-1"}},
	})
	v := m.View()
	for _, want := range []string{"Direct", "Running tunnel", "Fake Relay"} {
		if !strings.Contains(v, want) {
			t.Errorf("missing %q:\n%s", want, v)
		}
	}
	for _, l := range strings.Split(v, "\n") {
		if w := lipgloss.Width(l); w > 80 {
			t.Fatalf("line %d wide:\n%s", w, v)
		}
	}
	m, _ = send(m, key("tab"))
	for _, want := range []route{routeTunnel, routeRelay, routeDirect} { // right cycles through them in order
		m, _ = send(m, tea.KeyMsg{Type: tea.KeyRight})
		if got := m.modal.(*sshModal).route; got != want {
			t.Fatalf("route %v, want %v", got, want)
		}
	}
}
