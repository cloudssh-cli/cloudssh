package config

import (
	"fmt"
	"strings"
)

// Hints are facts about the chosen cloud that make the starter file's comments
// specific without this package naming a cloud: the ssh_method values besides
// SSHMethodSSH and the screens view accepts. Empty fields fall back to
// generic wording.
type Hints struct {
	SSHMethods []string // e.g. the cloud's short-lived-key service
	Views      []string // "dashboard" and the cloud's resource keys
}

// Template renders cfg as a commented YAML config file: what `cloudssh config
// init` writes. Every setting is listed with its value from cfg, so loading the
// result gives cfg back.
func Template(cfg Config, h Hints) string {
	sshChoices := "ssh (your own keys) or the cloud's short-lived-key service (see the README)"
	if len(h.SSHMethods) > 0 {
		sshChoices = "ssh (your own keys) or " + strings.Join(h.SSHMethods, ", ") + " (short-lived key, no key pair)"
	}
	viewChoices := "dashboard or a resource key of the cloud; empty opens its first resource"
	if len(h.Views) > 0 {
		viewChoices = strings.Join(h.Views, ", ") + "; empty opens the first resource"
	}
	var b strings.Builder
	line := func(key string, value any, comment string) {
		kv := fmt.Sprintf("%s: %s", key, yamlValue(value))
		fmt.Fprintf(&b, "%-36s # %s\n", kv, comment)
	}
	b.WriteString("# cloudssh configuration. Command-line flags override these settings.\n")
	b.WriteString("# Show this file with `cloudssh config view`, change it with `cloudssh config edit`.\n\n")
	line("cloud", cfg.Cloud, "which cloud to browse; also --cloud")
	line("profile", cfg.Profile, "sign-in profile; empty uses the cloud's default; also --profile")
	line("region", cfg.Region, "empty uses the profile's region; also --region")
	line("ssh_method", cfg.SSHMethod, "default connection method: "+sshChoices+"; also --ssh-method")
	line("pem_files_path", cfg.PemFilesPath, "directory of <key-pair-name>.pem files passed to ssh with -i")
	line("default_ip_type", cfg.DefaultIP, "private or public")
	line("view", cfg.View, "screen opened first: "+viewChoices)
	line("page_size", cfg.PageSize, "rows per page (minimum 5)")
	line("prefetch_pages", cfg.Prefetch, "pages loaded in the background after the first")
	line("search_prefetch_pages", cfg.SearchPrefetch, "extra pages loaded when search opens")
	line("prefetch_delay_ms", cfg.PrefetchDelayMs, "pause between background pages")
	line("skip_splash", cfg.SkipSplash, "start without the splash screen")
	line("theme", cfg.Theme, "auto (follows the terminal), dark, light or your own; also --theme")
	line("log_file", cfg.LogFile, "debug log file; empty = no log; also --log-file or $CLOUDSSH_LOG")
	line("log_debug", cfg.LogDebug, "more detail in the log; also --debug")
	return b.String()
}

// yamlValue writes v as a YAML scalar, quoting strings that are empty or would
// not read back as the same string.
func yamlValue(v any) string {
	s, ok := v.(string)
	if !ok {
		return fmt.Sprint(v)
	}
	if s == "" || strings.ContainsAny(s, ":#'\"{}[],&*!|>%@`") || strings.TrimSpace(s) != s {
		return fmt.Sprintf("%q", s)
	}
	switch strings.ToLower(s) {
	case "true", "false", "yes", "no", "on", "off", "null", "~":
		return fmt.Sprintf("%q", s)
	}
	return s
}
