# Configuration and themes

## Config file

Config (`~/.config/cloudssh/config.yaml`, `$XDG_CONFIG_HOME/cloudssh/config.yaml` when set, or `--config`):

```sh
cloudssh config init    # write the file with every default setting, each explained (--force to overwrite)
cloudssh config view    # print the file's path, then its contents (the defaults if there is no file yet)
cloudssh config edit    # open it in $VISUAL or $EDITOR (vi if neither is set); mistakes are reported on save
```

All three take `--config` to work on another file. A full file looks like this:

```yaml
cloud: aws
profile: default
region: us-east-1
pem_files_path: ~/.cloudssh/pems   # <key-pair-name>.pem is passed with -i (alone, IdentitiesOnly) when present; a too-open (not 600) key is flagged in the ssh dialog; when the .pem is missing the dialog asks for a key file and will not connect without one (or use the temporary-key method)
default_ip_type: private           # or public
ssh_method: ssh                    # or instance-connect on AWS: preselect EC2 Instance Connect (no key pair) so you need not pick it on every connect; also --ssh-method
page_size: 100                     # rows per page (AWS allows up to 1000 for EC2/VPC, 100 for Auto Scaling; EKS is capped lower)
prefetch_pages: 3                  # pages loaded in the background after the first
search_prefetch_pages: 10          # extra pages loaded when you open search
prefetch_delay_ms: 250             # pause between background pages
view: ec2                          # dashboard, ec2, ecs, eks, asg or vpc
skip_splash: false
log_file: ""                        # debug log (sign-in timing, errors, ssh commands); or --log-file / $CLOUDSSH_LOG
log_debug: false                    # more detail (or --debug)
theme: auto                        # auto (follows the terminal, dark if unknown), dark or light; also --theme
```

## Themes

`theme: auto` (the default) follows your terminal: light background gets `light`, dark or unknown gets `dark`. Pick one with `theme:` in the config or `--theme dark|light|<yours>`.

Your own themes are YAML files in `~/.config/cloudssh/themes/` (`$XDG_CONFIG_HOME/cloudssh/themes/` when set). The file name is the theme name: `nord.yaml` is used with `--theme nord`. Anything you leave out comes from `base` (`dark` by default, or `light`); naming a file `dark.yaml` or `light.yaml` replaces that built-in.

```yaml
# ~/.config/cloudssh/themes/nord.yaml
base: dark
colors:
  border: "#88C0D0"     # panel borders and cell text
  title: "#B48EAD"      # titles, header keys, sort marker
  highlight: "#81A1C1"  # selected row, status line, search chip
  strong: "#ECEFF4"     # column headings
  muted: "#7B88A1"      # secondary text
  ok: "#A3BE8C"         # running / available
  warn: "#EBCB8B"       # pending / warnings
  err: "#BF616A"        # stopped / errors
  on_fill: "#2E3440"    # text on filled backgrounds (selection, breadcrumbs)
  help_key: "#EBCB8B"   # key names on the help page
  help_head: "#88C0D0"  # help section headings
  fade: "#2E3440"       # the splash logo fades into this: your terminal background
```

Colours are `#rrggbb`. A file with a mistake is skipped, and choosing it tells you what is wrong.
