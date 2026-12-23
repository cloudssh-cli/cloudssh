// Package scripts holds tests for the shell scripts in this directory.
package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

const changelog = `# Changelog

## [0.2.0](https://example.com/compare/v0.1.3...v0.2.0) (2026-01-02)

### Features

* new thing

## [0.1.3](https://example.com/compare/v0.1.2...v0.1.3) (2026-01-01)

* old thing
`

// releaseRepo makes a git repo whose "release" branch plays the Release PR branch.
func releaseRepo(t *testing.T, manifest string, tags ...string) string {
	t.Helper()
	dir := t.TempDir()
	for name, body := range map[string]string{".release-please-manifest.json": manifest, "CHANGELOG.md": changelog} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git := func(args ...string) {
		t.Helper()
		args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false", "-c", "tag.gpgsign=false"}, args...)
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	git("init", "-q")
	git("checkout", "-q", "-b", "release")
	git("add", ".")
	git("commit", "-q", "-m", "release")
	for _, tag := range tags {
		git("tag", tag)
	}
	return dir
}

func runScript(t *testing.T, dir, branch string, args ...string) (string, error) {
	t.Helper()
	script, err := filepath.Abs("release-candidate.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("sh", append([]string{script}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "RELEASE_BRANCH="+branch)
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func TestReleaseCandidateTag(t *testing.T) {
	tests := []struct {
		name     string
		manifest string
		branch   string
		tags     []string
		want     string // the tag, or part of the error when wantErr
		wantErr  bool
	}{
		{name: "first", manifest: `{".":"0.2.0"}`, tags: []string{"v0.1.3"}, want: "v0.2.0-rc.1"},
		{name: "spaced manifest", manifest: "{\n  \".\": \"0.2.0\"\n}", want: "v0.2.0-rc.1"},
		{name: "numeric order", manifest: `{".":"0.2.0"}`, tags: []string{"v0.2.0-rc.2", "v0.2.0-rc.9", "v0.2.0-rc.10"}, want: "v0.2.0-rc.11"},
		{name: "other versions do not count", manifest: `{".":"0.2.0"}`, tags: []string{"v0.1.4-rc.3"}, want: "v0.2.0-rc.1"},
		{name: "already released", manifest: `{".":"0.2.0"}`, tags: []string{"v0.2.0-rc.1", "v0.2.0"}, want: "already released", wantErr: true},
		{name: "no release PR", manifest: `{".":"0.2.0"}`, branch: "missing", want: "no Release PR branch", wantErr: true},
		{name: "bad manifest", manifest: `{}`, want: "cannot read", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			branch := tt.branch
			if branch == "" {
				branch = "release"
			}
			got, err := runScript(t, releaseRepo(t, tt.manifest, tt.tags...), branch, "tag")
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v (output %q)", err, tt.wantErr, got)
			}
			if tt.wantErr && !strings.Contains(got, tt.want) || !tt.wantErr && got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestReleaseCandidateNotes(t *testing.T) {
	got, err := runScript(t, releaseRepo(t, `{".":"0.2.0"}`), "release", "notes", "v0.2.0-rc.1")
	if err != nil {
		t.Fatalf("%v\n%s", err, got)
	}
	for _, want := range []string{"VERSION=0.2.0-rc.1 sh", "* new thing"} {
		if !strings.Contains(got, want) {
			t.Errorf("notes lack %q:\n%s", want, got)
		}
	}
	for _, not := range []string{"* old thing", "compare/v0.1.3...v0.2.0"} {
		if strings.Contains(got, not) {
			t.Errorf("notes contain %q:\n%s", not, got)
		}
	}
}
