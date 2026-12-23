package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/cloudssh-cli/cloudssh/internal/cloud"
	"github.com/cloudssh-cli/cloudssh/internal/config"
	"github.com/cloudssh-cli/cloudssh/internal/provider"
)

// newConfigCmd is `cloudssh config`: create, show and edit the config file.
// *cfgPath is the root's --config flag ("" = the default location).
func newConfigCmd(cfgPath *string) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Create, show or edit the config file",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return c.Help()
		},
	}

	var force bool
	initCmd := &cobra.Command{
		Use:   "init",
		Short: "Write a config file with the default settings, each explained",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			path, _, err := resolveConfigPath(*cfgPath)
			if err != nil {
				return err
			}
			if !force {
				if _, err := os.Stat(path); err == nil {
					return fmt.Errorf("%s already exists: change it with `cloudssh config edit`, or overwrite it with `cloudssh config init --force`", path)
				}
			}
			if err := writeStarter(path); err != nil {
				return err
			}
			_, err = fmt.Fprintf(c.OutOrStdout(), "Wrote %s\nChange it with `cloudssh config edit`.\n", path)
			return err
		},
	}
	initCmd.Flags().BoolVarP(&force, "force", "f", false, "overwrite an existing config file")

	viewCmd := &cobra.Command{
		Use:   "view",
		Short: "Print the config file's path and contents",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			path, explicit, err := resolveConfigPath(*cfgPath)
			if err != nil {
				return err
			}
			return viewConfig(c.OutOrStdout(), path, explicit)
		},
	}

	editCmd := &cobra.Command{
		Use:   "edit",
		Short: "Open the config file in $VISUAL or $EDITOR (created with the defaults first if missing)",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			path, _, err := resolveConfigPath(*cfgPath)
			if err != nil {
				return err
			}
			return editConfig(c.InOrStdin(), c.OutOrStdout(), c.ErrOrStderr(), path)
		},
	}

	cmd.AddCommand(initCmd, viewCmd, editCmd)
	return cmd
}

// resolveConfigPath returns the --config value, or the default location when
// it is empty; explicit reports whether the user named the file.
func resolveConfigPath(flag string) (path string, explicit bool, err error) {
	if flag != "" {
		return config.ExpandHome(flag), true, nil
	}
	p, err := config.DefaultPath()
	return p, false, err
}

// writeStarter writes the commented default config to path, creating its directory.
func writeStarter(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	cfg := config.Default()
	body := config.Template(cfg, cloudHints(cfg.Cloud))
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		return fmt.Errorf("write config: %w", err)
	}
	return nil
}

// viewConfig prints the path, then the file. A missing file at the default
// location is not an error: the built-in defaults apply, and they are shown.
func viewConfig(w io.Writer, path string, explicit bool) error {
	data, err := os.ReadFile(path) //nolint:gosec // path is the user-chosen config file
	switch {
	case err == nil:
		_, err = fmt.Fprintf(w, "# %s\n\n%s", path, data)
		return err
	case errors.Is(err, os.ErrNotExist) && !explicit:
		cfg := config.Default()
		_, err = fmt.Fprintf(w, "# %s (does not exist yet: these built-in defaults apply; create it with `cloudssh config init`)\n\n%s",
			path, config.Template(cfg, cloudHints(cfg.Cloud)))
		return err
	default:
		return fmt.Errorf("read config: %w", err)
	}
}

// editConfig opens path in the user's editor, creating it first when missing,
// then checks the result so a typo is reported now rather than at next start.
func editConfig(in io.Reader, out, errw io.Writer, path string) error {
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		if err := writeStarter(path); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "Created %s with the default settings\n", path); err != nil {
			return err
		}
	}
	editor := editorCommand()
	args := append(editor[1:], path)
	cmd := exec.Command(editor[0], args...) //nolint:gosec // the user's own $VISUAL/$EDITOR on their own config file
	cmd.Stdin, cmd.Stdout, cmd.Stderr = in, out, errw
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %q: %w (set $VISUAL or $EDITOR to choose another)", strings.Join(editor, " "), err)
	}
	if err := checkConfig(path); err != nil {
		return fmt.Errorf("%w\nfix it with `cloudssh config edit`", err)
	}
	_, err := fmt.Fprintf(out, "Saved %s\n", path)
	return err
}

// editorCommand is $VISUAL, else $EDITOR, else the platform's basic editor,
// split into words so values like "code --wait" work.
func editorCommand() []string {
	for _, env := range []string{"VISUAL", "EDITOR"} {
		if f := strings.Fields(os.Getenv(env)); len(f) > 0 {
			return f
		}
	}
	if runtime.GOOS == "windows" {
		return []string{"notepad"}
	}
	return []string{"vi"}
}

// checkConfig loads path and checks the settings that would otherwise only
// fail at start: the cloud name and the ssh_method that cloud offers.
func checkConfig(path string) error {
	cfg, err := config.Load(path, true)
	if err != nil {
		return err
	}
	if !slices.Contains(cloud.Names(), cfg.Cloud) {
		return fmt.Errorf("cloud %q is not supported (available: %s)", cfg.Cloud, strings.Join(cloud.Names(), ", "))
	}
	if prov := demoProvider(cfg.Cloud); prov != nil {
		if err := validateSSHMethod(cfg.SSHMethod, prov); err != nil {
			return err
		}
		return validateView(cfg.View, prov)
	}
	return nil
}

// demoProvider opens the cloud on its built-in sample data, which needs no
// account or network, to learn what it offers. nil if it has no demo data.
func demoProvider(name string) provider.Provider {
	if !slices.Contains(cloud.Names(), name) {
		return nil
	}
	prov, err := cloud.Open(context.Background(), name, provider.Options{Demo: true, PageSize: demoPageSize})
	if err != nil {
		return nil
	}
	return prov
}

// cloudHints describes the cloud's ssh_method and view choices for the
// starter file's comments.
func cloudHints(name string) config.Hints {
	var h config.Hints
	prov := demoProvider(name)
	if prov == nil {
		return h
	}
	if auth, ok := prov.(provider.Authorizer); ok {
		h.SSHMethods = []string{auth.AuthName()}
	}
	h.Views = []string{"dashboard"}
	for _, r := range prov.Resources() {
		h.Views = append(h.Views, r.Key())
	}
	return h
}
