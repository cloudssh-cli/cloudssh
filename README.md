# cloudssh

[![CI](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml/badge.svg)](https://github.com/cloudssh-cli/cloudssh/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/cloudssh-cli/cloudssh)](https://github.com/cloudssh-cli/cloudssh/releases)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![OpenSSF Scorecard](https://api.securityscorecards.dev/projects/github.com/cloudssh-cli/cloudssh/badge)](https://securityscorecards.dev/viewer/?uri=github.com/cloudssh-cli/cloudssh)

**Browse your cloud and SSH into it, without leaving the terminal.** A [k9s](https://k9scli.io)-style UI for AWS today, with other clouds on the roadmap.

**[Try it in your browser](https://cloudssh-cli.github.io/)** · [Install](#install) · [Keys](#keys) · [Docs](#documentation)

![cloudssh demo](docs/demo.gif)

## Install

```sh
brew install cloudssh-cli/tap/cloudssh
```

macOS and Linux, amd64 and arm64. On Windows, use [WSL](docs/install.md#supported-platforms).

<details>
<summary><b>No Homebrew?</b> Use the install script</summary>

Verifies the checksum, no sudo needed:

```sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | sh
```

Or [download a binary, try a release candidate or build from source](docs/install.md).

</details>

> [!TIP]
> **No AWS account needed to try it.** `cloudssh --demo` runs on sample data and never touches the network.

Then sign in with a profile you already have:

```sh
cloudssh --profile prod --region us-east-1
```

## Features

| Feature | What you get |
|---|---|
| **Drill down** | EC2, ECS, EKS, Auto Scaling Groups and VPCs, from cluster to instance |
| **Real SSH** | Runs your own `ssh`, so `~/.ssh/config`, agents and ProxyJump all work |
| **No key pair needed** | Connect with [EC2 Instance Connect](docs/connecting.md#ec2-instance-connect) (`--ssh-method instance-connect`) |
| **Private instances** | Use [SSM Session Manager](docs/connecting.md#ssm-session-manager) (0.3.0 and later) or [your own tunnel](docs/connecting.md#private-instances-use-your-own-tunnel) |
| **Fast search** | `web\|api !canary` finds web or api, but not canary ([syntax](docs/usage.md#searching-and-filtering)) |
| **Read-only access** | Enough to browse everything ([IAM policy](docs/iam.md)) |
| **Your sign-in** | Profiles, SSO, environment keys or an instance role |
| **Themes** | Dark, light or [your own](docs/configuration.md#themes) |

## Keys

| Key | Action |
|---|---|
| <kbd>1</kbd> – <kbd>5</kbd> | EC2, ECS, EKS, ASG, VPC |
| <kbd>enter</kbd> | open the row, or SSH into an instance |
| <kbd>esc</kbd> | go back |
| <kbd>S</kbd> | SSH options |
| <kbd>/</kbd> | search |
| <kbd>F</kbd> | filter on the server |
| <kbd>p</kbd> | switch profile |
| <kbd>?</kbd> | all keys |

## Documentation

- **[Usage](docs/usage.md)**: signing in, all keys, search syntax
- **[Connecting](docs/connecting.md)**: Instance Connect, SSM, private instances
- **[Configuration](docs/configuration.md)**: config file and themes
- **[IAM permissions](docs/iam.md)**: the exact policy
- **[Installing](docs/install.md)**: downloads, verification, source builds
- **[Contributing](CONTRIBUTING.md)**: everything runs in Docker, no Go toolchain needed

> [!WARNING]
> **cloudssh opens sessions to real machines, possibly production.** Check the `Auth:` and `Cloud:` lines in the header before you connect. You are responsible for what you connect to, and the software comes with no warranty.

## License

[MIT](LICENSE)
