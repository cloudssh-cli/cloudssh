# Changelog

## [0.3.0](https://github.com/cloudssh-cli/cloudssh/compare/v0.2.0...v0.3.0) (2026-12-25)


### Features

* **aws:** connect to EC2 through SSM Session Manager ([#60](https://github.com/cloudssh-cli/cloudssh/issues/60)) ([8fe373a](https://github.com/cloudssh-cli/cloudssh/commit/8fe373a6f40e497dbaf67d8d6734cb09d2a43613)), refs [#19](https://github.com/cloudssh-cli/cloudssh/issues/19)


### Fixes

* **deps:** bump the go-deps group across 1 directory with 12 updates ([#63](https://github.com/cloudssh-cli/cloudssh/issues/63)) ([f6a8b41](https://github.com/cloudssh-cli/cloudssh/commit/f6a8b416bf3f953033216fe5d5b2eab93eb22334))

## [0.2.0](https://github.com/cloudssh-cli/cloudssh/compare/v0.1.3...v0.2.0) (2026-12-23)


### Features

* **cli:** add config init, view and edit commands ([#58](https://github.com/cloudssh-cli/cloudssh/issues/58)) ([c949ae5](https://github.com/cloudssh-cli/cloudssh/commit/c949ae5b71d7267bbf692091ea486a6cdcbf9aad))


### Fixes

* **sshx:** end options before a bare address; add PR-title lint and hygiene fixes ([#49](https://github.com/cloudssh-cli/cloudssh/issues/49)) ([515df34](https://github.com/cloudssh-cli/cloudssh/commit/515df3461cf055cbf2b11d1004b4ccb92bb196ff))

## [0.1.3](https://github.com/cloudssh-cli/cloudssh/compare/v0.1.2...v0.1.3) (2026-11-15)

This release ships everything in 0.1.2 (below). The 0.1.2 tag was created but its release run failed while signing, so **0.1.2 has no downloads: use 0.1.3**.

### Fixes

* **Release signing:** the release pipeline signs `checksums.txt` as a single Sigstore bundle, `checksums.txt.sigstore.json` (cosign v3 format), instead of separate `.sig` and `.pem` files. To verify a download:

  ```sh
  cosign verify-blob checksums.txt --bundle checksums.txt.sigstore.json \
    --certificate-identity-regexp 'https://github.com/cloudssh-cli/cloudssh/' \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com
  ```

  Releases up to 0.1.1 keep their `.sig` and `.pem` files. ([#43](https://github.com/cloudssh-cli/cloudssh/pull/43))

### Upgrading

`brew upgrade cloudssh`, or run the install script again.

## [0.1.2](https://github.com/cloudssh-cli/cloudssh/compare/v0.1.1...v0.1.2) (2026-11-15)

A small release: a clearer way to make EC2 Instance Connect your default, plus dependency and CI updates. No breaking changes.

### Configuration

* **Make Instance Connect the default with `ssh_method: instance-connect`** (or `--ssh-method instance-connect`). The SSH dialog then opens with EC2 Instance Connect already selected, so you no longer pick it on every connect. Each cloud now names its own method, so other clouds will use their own word here. Typos are rejected with the valid choices. The previous value `temporary-key` keeps working, so existing configs need no change. ([#41](https://github.com/cloudssh-cli/cloudssh/pull/41))

### Dependencies

* AWS SDK: `service/autoscaling` 1.81.0 → 1.82.0, `service/ec2` 1.345.0 → 1.346.0. ([#39](https://github.com/cloudssh-cli/cloudssh/pull/39))

### Build and CI

* All CodeQL steps now run action v4 together, and Dependabot groups them so they always move in step ([#36](https://github.com/cloudssh-cli/cloudssh/pull/36)); `actions/setup-go` 5 → 7 and `sigstore/cosign-installer` 3 → 4 ([#38](https://github.com/cloudssh-cli/cloudssh/pull/38), [#32](https://github.com/cloudssh-cli/cloudssh/pull/32)).
* End-to-end tests no longer depend on wall-clock timing, which removes the intermittent macOS CI failures ([#37](https://github.com/cloudssh-cli/cloudssh/pull/37)).

### Upgrading

`brew upgrade cloudssh`, or run the install script again.

## [0.1.1](https://github.com/cloudssh-cli/cloudssh/compare/v0.1.0...v0.1.1) (2026-11-15)

A maintenance release: dependency updates, a tidier Homebrew tap and supply-chain hardening. There are no changes to cloudssh's features. Upgrade with `brew upgrade cloudssh`, or run the install script again.

### Dependencies

* AWS SDK for Go v2: `service/ec2` 1.341.0 → 1.345.0 and `config` 1.33.10 → 1.33.18
* `charmbracelet/x/ansi` 0.11.6 → 0.11.9

### Distribution

* The Homebrew formula is now published under `Formula/` in [cloudssh-cli/homebrew-tap](https://github.com/cloudssh-cli/homebrew-tap)
* README: the tap is live

### Security and supply chain

* CodeQL code scanning and OpenSSF Scorecard run on the repository; secret scanning with push protection and Dependabot security updates are enabled
* GitHub Actions are pinned to commit SHAs, and the release workflow's token is read-only by default
* Release archives keep their cosign-signed `checksums.txt` and per-archive SBOMs (see "Verify your download" in the README)

## [0.1.0](https://github.com/cloudssh-cli/cloudssh/releases/tag/v0.1.0) (2026-11-14)

The first public release of **cloudssh**: a [k9s](https://k9scli.io)-style terminal UI for browsing your cloud resources and SSHing into them. AWS is supported today; the provider layer is cloud-agnostic, so other clouds can follow.

### Highlights

- **Browse AWS in the terminal:** EC2 instances, ECS (clusters → services → tasks), EKS (clusters → node groups), Auto Scaling Groups and VPCs (→ subnets), plus a dashboard overview.
- **Drill down:** press `enter` to follow a resource to the instances behind it, with back/forward through the views you visited.
- **SSH with the real `ssh`:** cloudssh suspends its UI, hands your terminal to `ssh` and resumes when you exit, so `~/.ssh/config`, agents and ProxyJump keep working.
- **EC2 Instance Connect:** connect with a short-lived key pushed through AWS instead of your own key, and reuse an already-running Instance Connect Endpoint tunnel for private instances.
- **Search and filter:** one small query language (`web&api`, `a|b`, `!canary`, groups) for in-app search and server-side filters, with paging and background loading for large fleets.
- **Sign-in that explains itself:** uses the standard AWS credential chain (profiles, SSO, environment keys, instance roles), always shows how you are signed in, and opens a Profiles screen when credentials are missing or expired.
- **Themes:** automatic light/dark, or your own YAML themes.
- **Try it without an account:** `cloudssh --demo` runs on built-in sample data with no cloud access.

### Install

```sh
brew install cloudssh-cli/tap/cloudssh
# or
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | sh
```

Binaries for macOS and Linux (amd64 and arm64) are attached below, with `checksums.txt` (signed with cosign) and an SBOM per archive. cloudssh needs the `ssh` client installed. See the README for how to verify a download.

### Notes

- Release binaries are not code-signed yet. Installing with brew or the script avoids the macOS Gatekeeper warning; a browser download may show it.
- Windows is not supported natively; use WSL with the Linux build.
- Feedback and issues are welcome on the [issue tracker](https://github.com/cloudssh-cli/cloudssh/issues).
