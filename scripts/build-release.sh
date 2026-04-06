#!/usr/bin/env bash
set -euo pipefail

# Build release tarballs for macOS/Linux amd64/arm64.
# Usage:
#   ./scripts/build-release.sh 0.1.0
#   ./scripts/build-release.sh v0.1.0
#   ./scripts/build-release.sh 0.1.0 /tmp/dist

RAW_VERSION="${1:-}"
OUT_DIR="${2:-dist}"

if [[ -z "$RAW_VERSION" ]]; then
  echo "Usage: $0 <version> [output-dir]" >&2
  exit 2
fi

VERSION="${RAW_VERSION#v}"
SEMVER_REGEX='^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?(\+[0-9A-Za-z.-]+)?$'
if ! [[ "$VERSION" =~ $SEMVER_REGEX ]]; then
  echo "Invalid version '$RAW_VERSION'. Use semantic versioning (for example 1.2.3 or v1.2.3)." >&2
  exit 2
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$REPO_ROOT"

mkdir -p "$OUT_DIR"

if ! command -v go >/dev/null 2>&1; then
  echo "go is required to build releases" >&2
  exit 1
fi

build_one() {
  local goos="$1"
  local goarch="$2"
  local name="leanforge_${VERSION}_${goos}_${goarch}"
  local staging

  staging="$(mktemp -d)"
  GOOS="$goos" GOARCH="$goarch" CGO_ENABLED=0 \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o "$staging/leanforge" ./cmd/leanforge

  cp README.md "$staging/README.md"
  cp docs/machine-setup-guide.md "$staging/machine-setup-guide.md"
  cp install.sh "$staging/install.sh"

  chmod +x "$staging/leanforge" "$staging/install.sh"

  tar -C "$staging" -czf "$OUT_DIR/${name}.tar.gz" .
  rm -rf "$staging"
}

build_one darwin amd64
build_one darwin arm64
build_one linux amd64
build_one linux arm64

(
  cd "$OUT_DIR"
  shasum -a 256 *.tar.gz > checksums.txt
)

echo "Release artifacts written to: $OUT_DIR"
ls -1 "$OUT_DIR" | sed 's/^/ - /'
