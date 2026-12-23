#!/bin/sh
# Helpers for the release-candidate mode of .github/workflows/release.yml. Run from a
# clone that has all tags and the Release PR branch (checkout with fetch-depth: 0).
#   release-candidate.sh tag        next RC tag, e.g. v0.2.0-rc.1
#   release-candidate.sh notes TAG  release notes for that RC (Markdown)
# The version comes from the open Release PR, so an RC is always named after the stable
# release it leads to. Prints only; creates no tag.
set -eu

# Branch release-please keeps the Release PR on.
RELEASE_BRANCH="${RELEASE_BRANCH:-origin/release-please--branches--main--components--cloudssh}"

die() { printf 'release-candidate: %s\n' "$*" >&2; exit 1; }

next_tag() {
  manifest=$(git show "$RELEASE_BRANCH:.release-please-manifest.json" 2>/dev/null) ||
    die "no Release PR branch ($RELEASE_BRANCH): nothing releasable has landed on main since the last release"
  base=$(printf '%s\n' "$manifest" | sed -n 's/.*"\." *: *"\([0-9]*\.[0-9]*\.[0-9]*\)".*/\1/p')
  [ -n "$base" ] || die "cannot read a X.Y.Z version from the Release PR's manifest"
  if git rev-parse -q --verify "refs/tags/v$base" >/dev/null; then
    die "v$base is already released: wait for release-please to open the next Release PR"
  fi
  last=$(git tag -l "v$base-rc.*" | sed 's/.*-rc\.//' | sort -n | tail -n 1)
  printf 'v%s-rc.%s\n' "$base" "$((${last:-0} + 1))"
}

notes() {
  tag="${1:-}"
  [ -n "$tag" ] || die "usage: release-candidate.sh notes TAG"
  cat <<NOTES
**Release candidate for testing, not a stable release.** Homebrew and the default install script stay on the latest stable version. To try this build:

\`\`\`sh
curl -fsSL https://raw.githubusercontent.com/cloudssh-cli/cloudssh/main/scripts/install.sh | VERSION=${tag#v} sh
\`\`\`

## Changes since the last stable release

NOTES
  # Newest CHANGELOG section, without its heading (that links to a tag that does not exist yet).
  git show "$RELEASE_BRANCH:CHANGELOG.md" | awk '/^## /{n++; next} n==1'
}

case "${1:-}" in
  tag) next_tag ;;
  notes) notes "${2:-}" ;;
  *) die "usage: release-candidate.sh tag | notes TAG" ;;
esac
