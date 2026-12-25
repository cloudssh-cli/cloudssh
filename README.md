# cloudssh

[![CI](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml/badge.svg)](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/cloudssh-cli/cloudssh)](https://github.com/cloudssh-cli/cloudssh/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/cloudssh-cli/cloudssh/badge)](https://securityscorecards.dev/viewer/?uri=github.com/cloudssh-cli/cloudssh)

A [k9s](https://k9scli.io)-style terminal UI for browsing cloud resources and SSHing into them. AWS today: EC2 instances, ECS (clusters → services → tasks), EKS (clusters → node groups), Auto Scaling Groups and VPCs (→ subnets). Other clouds are on the roadmap.

SSH is the real `ssh` binary: cloudssh suspends its UI, hands your terminal to `ssh`, and resumes when you exit, so `~/.ssh/config`, agents and ProxyJump all work.

**Website:** [cloudssh-cli.github.io](https://cloudssh-cli.github.io/), with a simulation you can try in the browser.

![cloudssh demo](docs/demo.gif)

## Install

**Supported platforms:** macOS and Linux (amd64 and arm64). Windows is not supported natively (cloudssh relies on a Unix `ssh`, `sh` and file permissions); on Windows, run it inside [WSL](https://learn.microsoft.com/windows/wsl/) using the Linux build.

Homebrew (macOS and Linux):

```sh
brew install cloudssh-cli/tap/cloudssh
```

Or the install script (macOS/Linux, verifies the checksum, no sudo needed):

```sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | sh
```

Or download a binary for your OS/arch from the GitHub Releases page and put it on your `PATH`. Verify with `checksums.txt`.

To try the next version early, pick a release candidate (`-rc.N`, marked "Pre-release") from the [releases page](https://github.com/cloudssh-cli/cloudssh/releases) and name it explicitly. Homebrew and the plain install command always give you the latest stable version:

```sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | VERSION=0.2.0-rc.1 sh
```

Build and run from source via Docker:

```sh
make build   # ./bin/cloudssh; linux by default, see "Build target" below
make run     # run the TUI in a container
```

### Verify your download

Each release's `checksums.txt` is signed with [cosign](https://github.com/sigstore/cosign) (keyless, via GitHub Actions) and every archive has an SBOM. To verify:

```sh
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp 'https://github.com/cloudssh-cli/cloudssh/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --check --ignore-missing checksums.txt
```

The install script and Homebrew verify checksums for you.

## Try it without an account

```sh
cloudssh --demo
```

Runs on built-in sample data (three realistic accounts: EC2, Auto Scaling, VPC, ECS, EKS, profiles to switch between, enough machines to page through). No cloud account or network is used, and SSH opens a harmless local shell that shows the command it would have run. The demo has 100+ machines and pages by 25, so background loading, `n` and the search limits are all easy to see; `--page-size 5` makes it more obvious.

## Usage

```sh
cloudssh --profile prod --region us-east-1
```

cloudssh uses the standard AWS credential chain (`--profile`, `AWS_PROFILE`, SSO, environment keys, instance role) and always shows how it is signed in at the top (`Auth: SSO (prod)`, `environment keys`, `instance role`, ...). If you use environment keys or a role there is nothing to set up.

If it cannot sign in (profile not found, no credentials yet, expired SSO session) the app still starts. It explains what is missing and opens the **Profiles** screen, a table of the profiles on your machine (auth type, region, details): pick one with `enter`, or press `r` to try again after `aws sso login` in another terminal. With no profiles at all it says so kindly and tells you how to create one. You can switch profile at any time with `p`.

Start on a specific screen with `--view dashboard|ec2|ecs|eks|asg|vpc`. Press `?` in the app for the full list of keys, including the sort key of every column on the current screen.

| Key | Action |
|---|---|
| `d` `0` | dashboard |
| `1`–`5` | EC2 · ECS · EKS · ASG · VPC (each view keeps its own drill-down stack) |
| `↑↓` `j k` · `pgup pgdn` · `g G` | move |
| `enter` | drill into the row (ASG → instances, VPC → subnets → instances, ECS cluster → services → tasks → instance, EKS cluster → node groups → instances); on instances, SSH |
| `esc` `[` · `]` | clear search, then go back one level inside the view (`[` goes back, `]` forward again) |
| `-` | toggle between this view and the previous one |
| `{` `}` | back / forward through the views you visited (dashboard, EC2, ECS, …), like a browser |
| `S` | SSH dialog: user, private/public IP, command preview, and a *Method* choice (`tab` to the row, `←/→` to change) to connect with [EC2 Instance Connect](#ec2-instance-connect) instead of your own key, and a *Route* choice to go through [SSM Session Manager](#ssm-session-manager) |
| `/` `f` `s` | search loaded rows. One syntax for search and filters: a space or `&` is AND, `\|` or `,` is OR, `!a` is NOT, `( )` groups. A space separates whole conditions, each evaluated on its own and ANDed: `web\|api !canary` = (web or api) and not canary; inside one condition `&` binds tighter than `\|` (`↑↓` in the box recall previous searches). The first page shows at once, the next few load in the background, and opening search loads more; the title shows `[25+]` while pages remain |
| `F` | server-side filters: every filter (name, state, type, AZ, IPs, ASG, …) is listed, fill in the ones you want; the same syntax as search (below); `R` resets them all |
| `shift`+letter | sort by a column, again to reverse (letters listed in `?`) |
| `r` · `R` | refresh · reset filters, search and sort to defaults |
| `n` `shift+→` | load next page |
| `p` | profiles: switch the sign-in profile at any time (`enter` uses it, `esc` goes back) |
| `?` | help |
| `q` | quit |

cloudssh only needs read access to your cloud account: see [docs/iam.md](docs/iam.md) for the exact IAM policy.

## Searching and filtering

The search box (`/`) and the filter dialog (`F`) understand the same small language. Search matches the rows already loaded; filters are sent to AWS where possible and always re-checked on what comes back, so every form below is exact.

| Write | Meaning |
|---|---|
| `web` | contains `web` (case-insensitive for search; filters follow what the field supports) |
| `web&api` | `web` **and** `api` |
| `web\|api` or `web,api` | `web` **or** `api` |
| `!canary` | **not** `canary` |
| `web&(api\|db)` | `web` and either `api` or `db` |
| `web api` | a space separates **whole conditions**, each evaluated on its own, then ANDed |
| `web\|api !canary` | (`web` or `api`) and not `canary` |
| `web&api\|db` | (`web` and `api`) or `db`: inside one condition `&` binds tighter than `\|` |
| `web \| api` | spaces next to `&`, `\|`, `!` or a bracket are ignored |

Think of every space as an invisible pair of parentheses. `!` applies to the one term or group right after it: `!(a\|b)` means neither.

**Escaping.** A backslash makes the next character plain text: `\|`, `\&`, `\(`, `\)`, `\,`, `\!` and `\ ` (an escaped space) are searched for literally, and `\\` is one backslash. For example `a\ b` finds the text `a b`, `\!x` finds `!x`, `a\|b` finds `a|b`. A `!` in the middle of a word (`a!b`) is already plain.

**Typing is forgiving.** A missing `)` is closed at the end and stray operators are ignored, so a half-typed query never errors. A query with nothing usable matches everything. In the filter dialog each field has its own query, and the fields are ANDed together; `R` clears them all.

**Paging.** Search covers the pages loaded so far (the footer says when more exist, and opening search loads more). Filters narrow the list on the server first, so they reach beyond what is loaded.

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

## EC2 Instance Connect

No key pair needed: in the SSH dialog move to *Method* with `tab` and press `→` (or make it the default with `ssh_method: instance-connect` in the config file, or `--ssh-method instance-connect`; the older value `temporary-key` still works). cloudssh generates a throwaway ed25519 key with `ssh-keygen`, pushes the public half to the instance with `SendSSHPublicKey` (valid for about 60 seconds), runs your system `ssh` with only that key, and deletes it when the session ends. No AWS CLI is needed.

Requirements: the IAM permission `ec2-instance-connect:SendSSHPublicKey`, an AMI with Instance Connect installed (Amazon Linux 2/2023, Ubuntu 20.04+), port 22 reachable from your machine, and the right user (the dialog pre-fills the AMI's default). Private-only instances need a network path (VPN, bastion); EC2 Instance Connect Endpoint tunnels are not supported yet.

## SSM Session Manager

Instances with no reachable address or no open port 22 can still be reached when they run the SSM agent. The SSH dialog offers a **Route: SSM Session Manager** choice (`tab` to *Route*, `←/→` to pick it): cloudssh then runs your system `ssh` with

```sh
ssh -o ProxyCommand='aws ssm start-session --target i-0abc123 --document-name AWS-StartSSHSession --parameters portNumber=22 --region <region> --profile <profile>' ec2-user@i-0abc123
```

using the region and profile the app is signed in with. It is still ssh, so it combines with your key, the pem file or the *EC2 Instance Connect* method, and the host key is stored under the instance id. For an instance with no address at all, it is the only route and is preselected.

Before the dialog opens cloudssh checks the route (`ssm:DescribeInstanceInformation`): when the AWS CLI v2 or the [Session Manager plugin](https://docs.aws.amazon.com/systems-manager/latest/userguide/session-manager-working-with-install-plugin.html) is missing, the instance is not managed or its agent is offline, the choice shows as *unavailable* and selecting it says why. Requirements: the instance has the SSM agent and an instance role with `AmazonSSMManagedInstanceCore`, sshd listens on the instance, and you have the permissions in [docs/iam.md](docs/iam.md#ssm-session-manager-optional).

## Private instances: use your own tunnel

cloudssh does not manage tunnels. If you already run one for an instance behind an [EC2 Instance Connect Endpoint](https://docs.aws.amazon.com/AWSEC2/latest/UserGuide/connect-using-eice.html), for example

```sh
aws ec2-instance-connect open-tunnel --instance-id i-0abc123 --local-port 2222
```

the SSH dialog notices it (it looks for `open-tunnel --local-port` processes that lead to the selected instance's SSH port) and offers a **Route: Running tunnel** choice (`tab` to it, `→` to switch). It is never chosen automatically, and the option does not appear when no matching tunnel runs. It combines with the Method choice (temporary key). The host key is stored under the instance id, so `known_hosts` stays valid whichever local port you pick.

Detection reads your local process list, so run the cloudssh binary directly (not `make run`, where the container cannot see your tunnel or `127.0.0.1`). Not available on Windows.

## Development

Everything runs in Docker; no Go toolchain is needed on your machine.

```sh
make check   # fmt + vet + lint + tests
make run     # run the TUI in a container (mounts ~/.aws and ~/.ssh read-only)
make help
```

### Build target

`make build` cross-compiles inside the container. With nothing configured it builds for the container's platform (linux). To always build for your own machine, set the target once, either in your shell profile:

```sh
export CLOUDSSH_BUILD_GOOS=darwin CLOUDSSH_BUILD_GOARCH=arm64
```

or in a gitignored `local.mk` at the repo root (`CLOUDSSH_BUILD_GOOS ?= darwin` / `CLOUDSSH_BUILD_GOARCH ?= arm64`). Variables set in the environment win over `local.mk`. They are intentionally not `GOOS`/`GOARCH`, which would also affect `make test` and `make lint`.

See [CONTRIBUTING.md](CONTRIBUTING.md).

## Use at your own risk

cloudssh acts with your own credentials: it lists real resources and opens SSH sessions to real machines (possibly production), and can push a short-lived key to a machine when you choose that method. Check the `Auth:` and `Cloud:` lines in the header (they show which account and region you are in) before connecting. You are responsible for what you connect to. The software comes with no warranty, as stated in the MIT license below.

## License

MIT
