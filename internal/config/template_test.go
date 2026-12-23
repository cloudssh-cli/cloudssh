package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestTemplateLoadsBackAsTheDefaults(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(Template(Default(), Hints{})), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p, true)
	if err != nil {
		t.Fatal(err)
	}
	if got != Default() {
		t.Fatalf("template drifted from Default():\n got %+v\nwant %+v", got, Default())
	}
}

func TestTemplateKeepsUnusualValues(t *testing.T) {
	cfg := Default()
	cfg.Profile, cfg.Region, cfg.LogFile, cfg.SkipSplash, cfg.PageSize = "yes", "eu: west", "/tmp/a #b.log", true, 7
	p := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(p, []byte(Template(cfg, Hints{})), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := Load(p, true)
	if err != nil {
		t.Fatal(err)
	}
	if got != cfg {
		t.Fatalf("got %+v\nwant %+v", got, cfg)
	}
}

func TestTemplateListsEverySetting(t *testing.T) {
	out := Template(Default(), Hints{})
	ty := reflect.TypeFor[Config]()
	for i := range ty.NumField() {
		key := ty.Field(i).Tag.Get("yaml")
		if !strings.Contains(out, "\n"+key+": ") {
			t.Errorf("template is missing %q", key)
		}
	}
}

func TestTemplateUsesHints(t *testing.T) {
	out := Template(Default(), Hints{SSHMethods: []string{"key-service"}, Views: []string{"dashboard", "vms"}})
	if !strings.Contains(out, "ssh (your own keys) or key-service") || !strings.Contains(out, "dashboard, vms") {
		t.Fatalf("hints not shown:\n%s", out)
	}
	generic := Template(Default(), Hints{})
	if !strings.Contains(generic, "short-lived-key service") {
		t.Fatalf("generic wording missing:\n%s", generic)
	}
}
