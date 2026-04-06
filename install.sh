#!/usr/bin/env bash
set -euo pipefail

# One-command installer for LeanForge on macOS and Linux.
# Installs uv if missing, syncs dependencies, and registers global VS Code MCP.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

log() { printf "\n[leanforge-install] %s\n" "$1"; }
err() { printf "\n[leanforge-install][error] %s\n" "$1" >&2; }

USE_PREBUILT=false
PREBUILT_ONLY=false
VERSION="${LEANFORGE_VERSION:-v0.1.0}"
RELEASE_BASE_URL="${LEANFORGE_RELEASE_BASE_URL:-}"
USE_HOMEBREW_TAP=false
HOMEBREW_TAP="${LEANFORGE_HOMEBREW_TAP:-gautampachnanda101/homebrew-tap}"

while [[ $# -gt 0 ]]; do
  case "$1" in
    --use-prebuilt)
      USE_PREBUILT=true
      shift
      ;;
    --prebuilt-only)
      USE_PREBUILT=true
      PREBUILT_ONLY=true
      shift
      ;;
    --version)
      VERSION="$2"
      shift 2
      ;;
    --release-base-url)
      RELEASE_BASE_URL="$2"
      shift 2
      ;;
    --use-homebrew-tap)
      USE_HOMEBREW_TAP=true
      shift
      ;;
    --homebrew-tap)
      HOMEBREW_TAP="$2"
      shift 2
      ;;
    *)
      err "Unknown option: $1"
      exit 2
      ;;
  esac
done

OS="$(uname -s)"
if [[ "$OS" != "Darwin" && "$OS" != "Linux" ]]; then
  err "Unsupported OS: $OS. Only macOS and Linux are supported."
  exit 1
fi

if [[ "$USE_HOMEBREW_TAP" == true ]]; then
  if [[ "$OS" != "Darwin" ]]; then
    err "Homebrew tap installer mode is only supported on macOS."
    exit 1
  fi

  if ! command -v brew >/dev/null 2>&1; then
    err "Homebrew is required for --use-homebrew-tap. Install Homebrew and rerun."
    exit 1
  fi

  formula_ref="${HOMEBREW_TAP}/leanforge"
  log "Installing LeanForge from Homebrew tap: $formula_ref"
  brew tap "$HOMEBREW_TAP"
  if brew list --versions "$formula_ref" >/dev/null 2>&1; then
    brew upgrade "$formula_ref" || true
  else
    brew install "$formula_ref"
  fi

  hash -r
  if ! command -v leanforge >/dev/null 2>&1; then
    err "Homebrew install completed, but 'leanforge' is not on PATH yet. Open a new terminal and rerun."
    exit 1
  fi

  leanforge version >/dev/null
  cat <<EOF

Install complete (Homebrew tap).

Tap: $HOMEBREW_TAP
Formula: $formula_ref

Next:
1) Reload your terminal if command lookup is stale.
2) Run: leanforge status
3) Optional MCP setup: ./scripts/install-vscode-global-mcp.sh

EOF
  exit 0
fi

if ! command -v python3 >/dev/null 2>&1; then
  err "python3 is required. Install Python 3.12+ and rerun."
  exit 1
fi

if ! command -v uv >/dev/null 2>&1; then
  log "uv not found. Installing uv..."
  if [[ "$OS" == "Darwin" ]] && command -v brew >/dev/null 2>&1; then
    brew install uv
  else
    curl -LsSf https://astral.sh/uv/install.sh | sh
  fi
fi

export PATH="$HOME/.local/bin:$PATH"

if ! command -v uv >/dev/null 2>&1; then
  err "uv installation not detected in PATH. Open a new terminal and rerun."
  exit 1
fi

log "Syncing project dependencies"
uv sync

mkdir -p "$HOME/.local/bin"

download_prebuilt() {
  local os_slug arch_slug artifact_url tmpdir archive

  case "$OS" in
    Darwin) os_slug="darwin" ;;
    Linux) os_slug="linux" ;;
    *) return 1 ;;
  esac

  case "$(uname -m)" in
    x86_64|amd64) arch_slug="amd64" ;;
    arm64|aarch64) arch_slug="arm64" ;;
    *)
      err "Unsupported CPU architecture: $(uname -m)"
      return 1
      ;;
  esac

  if [[ -z "$RELEASE_BASE_URL" ]]; then
    err "No release base URL configured. Set LEANFORGE_RELEASE_BASE_URL or --release-base-url."
    return 1
  fi

  tmpdir="$(mktemp -d)"
  archive="$tmpdir/leanforge.tar.gz"
  artifact_url="${RELEASE_BASE_URL%/}/${VERSION}/leanforge_${VERSION#v}_${os_slug}_${arch_slug}.tar.gz"

  log "Downloading prebuilt binary: $artifact_url"
  if ! curl -fL "$artifact_url" -o "$archive"; then
    rm -rf "$tmpdir"
    return 1
  fi

  tar -xzf "$archive" -C "$tmpdir"
  if [[ ! -f "$tmpdir/leanforge" ]]; then
    err "Prebuilt archive is missing leanforge binary"
    rm -rf "$tmpdir"
    return 1
  fi
  install -m 0755 "$tmpdir/leanforge" "$HOME/.local/bin/leanforge"
  rm -rf "$tmpdir"
  return 0
}

build_from_source() {
  if ! command -v go >/dev/null 2>&1; then
    log "go not found. Installing Go toolchain..."
    if [[ "$OS" == "Darwin" ]] && command -v brew >/dev/null 2>&1; then
      brew install go
    elif command -v apt-get >/dev/null 2>&1; then
      sudo apt-get update && sudo apt-get install -y golang
    elif command -v dnf >/dev/null 2>&1; then
      sudo dnf install -y golang
    elif command -v pacman >/dev/null 2>&1; then
      sudo pacman -Sy --noconfirm go
    else
      err "Unable to auto-install Go. Install Go 1.22+ and rerun."
      exit 1
    fi
  fi

  log "Building leanforge binary from source"
  go build -trimpath -ldflags "-s -w" -o "$HOME/.local/bin/leanforge" ./cmd/leanforge
}

if [[ "$USE_PREBUILT" == true ]]; then
  if download_prebuilt; then
    log "Installed prebuilt leanforge binary"
  elif [[ "$PREBUILT_ONLY" == true ]]; then
    err "Prebuilt install failed and --prebuilt-only was set"
    exit 1
  else
    log "Prebuilt download failed; falling back to local source build"
    build_from_source
  fi
else
  build_from_source
fi

chmod +x machine-setup.sh scripts/install-vscode-global-mcp.sh

log "Installing global VS Code MCP entry (leanforge-global)"
./scripts/install-vscode-global-mcp.sh

log "Smoke check: leanforge CLI"
uv run python -m mcp_server.cli status >/dev/null
"$HOME/.local/bin/leanforge" version >/dev/null

cat <<'EOF'

Install complete.

Next:
0) If 'leanforge' is not found in this terminal, run:
  export PATH="$HOME/.local/bin:$PATH"
  hash -r
1) Reload VS Code window.
2) Use MCP server: leanforge-global
3) Try natural language CLI:
  leanforge ask "show git status"

Optional prebuilt install mode:
  LEANFORGE_RELEASE_BASE_URL=<base-url> ./install.sh --use-prebuilt --version ${VERSION}

Optional Homebrew tap install mode (macOS):
  ./install.sh --use-homebrew-tap
  ./install.sh --use-homebrew-tap --homebrew-tap gautampachnanda101/homebrew-tap

Python CLI is still available for rapid iteration:
  uv run python -m mcp_server.cli ask "show recent commits"

Optional macOS bootstrap:
   ./machine-setup.sh
EOF
