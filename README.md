# cloudssh

[![CI](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml/badge.svg)](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/cloudssh-cli/cloudssh)](https://github.com/cloudssh-cli/cloudssh/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/cloudssh-cli/cloudssh/badge)](https://securityscorecards.dev/viewer/?uri=github.com/cloudssh-cli/cloudssh)

A [k9s](https://k9scli.io)-style terminal UI for browsing cloud resources and SSHing into them. AWS today, other clouds are on the roadmap.

SSH is the real `ssh` binary: cloudssh suspends its UI, hands your terminal to `ssh`, and resumes when you exit, so `~/.ssh/config`, agents and ProxyJump all work.

**Website:** [cloudssh-cli.github.io](https://cloudssh-cli.github.io/), with a simulation you can try in the browser.

![cloudssh demo](docs/demo.gif)

## Install

**Supported platforms:** macOS and Linux (amd64 and arm64). Windows is not supported natively (cloudssh relies on a Unix `ssh`, `sh` and file permissions); on Windows, run it inside [WSL](https://learn.microsoft.com/windows/wsl/) using the Linux build.

Homebrew:

```sh
brew install cloudssh-cli/tap/cloudssh
```

Or the install script (verifies the checksum, no sudo needed):

```sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | sh
```

[More ways to install](docs/install.md): binary download, signature verification, release candidates, building from source.

## Try it without an account

```sh
cloudssh --demo
```

Runs on built-in sample data. No cloud account or network is used, and SSH opens a harmless local shell that shows the command it would have run.

## Features

- **Browse and drill down:** EC2 instances, ECS (clusters → services → tasks), EKS (clusters → node groups), Auto Scaling Groups and VPCs (→ subnets).
- **Search and filter** with one small language: `web|api !canary` is (web or api) and not canary. [Syntax](docs/usage.md#searching-and-filtering)
- **SSH your way:** your own keys, a throwaway key through [EC2 Instance Connect](docs/connecting.md#ec2-instance-connect) (`--ssh-method instance-connect`), [SSM Session Manager](docs/connecting.md#ssm-session-manager) (from version 0.3.0) or [a tunnel you already run](docs/connecting.md#private-instances-use-your-own-tunnel).
- **Your AWS sign-in as it is:** profiles, SSO, environment keys or an instance role. Switch profile at any time with `p`.
- **Read-only access is enough** to browse. [Exact IAM policy](docs/iam.md)
- **Themes and a config file.** [Configuration](docs/configuration.md)

## Usage

```sh
cloudssh --profile prod --region us-east-1
```

| Key | Action |
|---|---|
| `d` · `1`–`5` | dashboard · EC2, ECS, EKS, ASG, VPC |
| `enter` | drill into the row; on instances, SSH |
| `esc` | clear search, then go back |
| `S` | SSH dialog: user, IP, method, command preview |
| `/` · `F` | search loaded rows · server-side filters |
| `p` | switch profile |
| `?` · `q` | help with every key · quit |

## Documentation

- [Usage](docs/usage.md): signing in, all keys, search and filter syntax
- [Connecting](docs/connecting.md): EC2 Instance Connect, SSM Session Manager, private instances
- [Configuration](docs/configuration.md): config file and themes
- [IAM permissions](docs/iam.md)
- [Installing](docs/install.md): downloads, verification, release candidates, source builds

## Contributing

Everything runs in Docker; no Go toolchain is needed on your machine. `make check` runs what CI runs and `make help` lists the rest. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Use at your own risk

cloudssh acts with your own credentials: it lists real resources and opens SSH sessions to real machines (possibly production), and can push a short-lived key to a machine when you choose that method. Check the `Auth:` and `Cloud:` lines in the header (they show which account and region you are in) before connecting. You are responsible for what you connect to. The software comes with no warranty, as stated in the MIT license below.

## License

MIT
