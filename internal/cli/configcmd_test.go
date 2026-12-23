package cli

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/cloudssh-cli/cloudssh/internal/config"
)

// isolate points the default config location at a temp dir and returns the
// default config path there.
func isolate(t *testing.T) string {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p, err := config.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConfigInitWritesTheDefaults(t *testing.T) {
	path := isolate(t)
	out, err := run(t, "config", "init")
	if err != nil || !strings.Contains(out, path) {
		t.Fatalf("out=%q err=%v", out, err)
	}
	cfg, err := config.Load(path, true)
	if err != nil || cfg != config.Default() {
		t.Fatalf("written file does not load as the defaults: %+v err=%v", cfg, err)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), "instance-connect") || !strings.Contains(string(data), "dashboard, ec2") {
		t.Fatalf("comments should name the cloud's choices:\n%s", data)
	}
	if runtime.GOOS != "windows" {
		if st, _ := os.Stat(path); st.Mode().Perm() != 0o600 {
			t.Fatalf("mode = %v, want 0600", st.Mode().Perm())
		}
	}
}

func TestConfigInitKeepsAnExistingFile(t *testing.T) {
	path := writeConfig(t, "profile: mine\n")
	_, err := run(t, "config", "init", "--config", path)
	if err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("err=%v", err)
	}
	if data, _ := os.ReadFile(path); string(data) != "profile: mine\n" {
		t.Fatalf("file was changed: %q", data)
	}
	if _, err := run(t, "config", "init", "--force", "-c", path); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), "ssh_method: ssh") {
		t.Fatalf("--force did not overwrite: %q", data)
	}
}

func TestConfigViewPrintsPathThenContents(t *testing.T) {
	path := writeConfig(t, "ssh_method: instance-connect\n")
	out, err := run(t, "--config", path, "config", "view")
	if err != nil {
		t.Fatal(err)
	}
	if want := "# " + path + "\n\nssh_method: instance-connect\n"; out != want {
		t.Fatalf("got %q, want %q", out, want)
	}
}

func TestConfigViewWithoutAFileShowsTheDefaults(t *testing.T) {
	path := isolate(t)
	out, err := run(t, "config", "view")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out, "# "+path+" (does not exist yet") || !strings.Contains(out, "config init") || !strings.Contains(out, "ssh_method: ssh") {
		t.Fatalf("out=%q", out)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("view must not create the file")
	}
	if _, err := run(t, "config", "view", "-c", filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Fatal("a missing --config file is an error")
	}
}

// fakeEditor installs a shell script as $EDITOR that runs body with the file as $1.
func fakeEditor(t *testing.T, body string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell-script editor")
	}
	p := filepath.Join(t.TempDir(), "editor.sh")
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil { //nolint:gosec // test script must be executable
		t.Fatal(err)
	}
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", p)
}

func TestConfigEditCreatesThenOpensTheFile(t *testing.T) {
	path := isolate(t)
	fakeEditor(t, `sed 's/^ssh_method: ssh /ssh_method: instance-connect /' "$1" > "$1.new" && mv "$1.new" "$1"`)
	out, err := run(t, "config", "edit")
	if err != nil {
		t.Fatalf("out=%q err=%v", out, err)
	}
	if !strings.Contains(out, "Created "+path) || !strings.Contains(out, "Saved "+path) {
		t.Fatalf("out=%q", out)
	}
	cfg, err := config.Load(path, true)
	if err != nil || cfg.SSHMethod != "instance-connect" {
		t.Fatalf("edit not kept: %+v err=%v", cfg, err)
	}
}

func TestConfigEditReportsMistakes(t *testing.T) {
	for name, c := range map[string]struct{ write, want string }{
		"yaml":       {"cloud: [", "parse config"},
		"ssh method": {"ssh_method: telnet", "instance-connect"},
		"cloud":      {"cloud: nimbus", "not supported"},
		"view":       {"view: nope", "not found"},
	} {
		t.Run(name, func(t *testing.T) {
			path := writeConfig(t, "")
			fakeEditor(t, `echo '`+c.write+`' > "$1"`)
			_, err := run(t, "config", "edit", "-c", path)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("err=%v, want it to mention %q", err, c.want)
			}
		})
	}
}

func TestConfigEditFailingEditor(t *testing.T) {
	fakeEditor(t, "exit 3")
	_, err := run(t, "config", "edit", "-c", writeConfig(t, ""))
	if err == nil || !strings.Contains(err.Error(), "$EDITOR") {
		t.Fatalf("err=%v", err)
	}
}

func TestEditorCommand(t *testing.T) {
	t.Setenv("VISUAL", "code --wait")
	t.Setenv("EDITOR", "nano")
	if got := strings.Join(editorCommand(), " "); got != "code --wait" {
		t.Fatalf("VISUAL should win, got %q", got)
	}
	t.Setenv("VISUAL", "")
	if got := strings.Join(editorCommand(), " "); got != "nano" {
		t.Fatalf("got %q", got)
	}
	t.Setenv("EDITOR", "")
	if got := editorCommand(); len(got) != 1 || got[0] == "" {
		t.Fatalf("want a fallback editor, got %q", got)
	}
}
