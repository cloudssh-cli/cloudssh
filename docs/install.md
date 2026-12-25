# Installing cloudssh

The [README](../README.md#install) has the Homebrew and install script commands. This page covers everything else.

## Supported platforms

macOS and Linux (amd64 and arm64). Windows is not supported natively (cloudssh relies on a Unix `ssh`, `sh` and file permissions); on Windows, run it inside [WSL](https://learn.microsoft.com/windows/wsl/) using the Linux build.

## Binary download

Download a binary for your OS/arch from the [GitHub Releases page](https://github.com/cloudssh-cli/cloudssh/releases) and put it on your `PATH`. Verify with `checksums.txt` ([how](#verify-your-download)).

## Verify your download

Each release's `checksums.txt` is signed with [cosign](https://github.com/sigstore/cosign) (keyless, via GitHub Actions) and every archive has an SBOM. To verify:

```sh
cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
  --certificate-identity-regexp 'https://github.com/cloudssh-cli/cloudssh/' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
sha256sum --check --ignore-missing checksums.txt
```

The install script and Homebrew verify checksums for you.

## Release candidates

To try the next version early, pick a release candidate (`-rc.N`, marked "Pre-release") from the [releases page](https://github.com/cloudssh-cli/cloudssh/releases) and name it explicitly. Homebrew and the plain install command always give you the latest stable version:

```sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | VERSION=0.3.0-rc.2 sh
```

## From source

Build and run from source via Docker:

```sh
make build   # ./bin/cloudssh; linux by default
make run     # run the TUI in a container (mounts ~/.aws and ~/.ssh read-only)
```

`make build` targets linux unless you set a [build target](../CONTRIBUTING.md#build-target).
