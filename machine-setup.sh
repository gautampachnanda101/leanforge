#!/usr/bin/env bash
set -euo pipefail

# macOS software engineering bootstrap script.
# Idempotent: installs missing packages and skips installed ones.

COLOR_MODE=auto
RUN_UPDATE=true
INSTALL_FORMULAS=true
INSTALL_CASKS=true
INSTALL_TMUX=false
START_EPOCH="$(date +%s)"

INSTALLED_FORMULAS=()
SKIPPED_FORMULAS=()
FAILED_FORMULAS=()
INSTALLED_CASKS=()
SKIPPED_CASKS=()
FAILED_CASKS=()
MANUAL_CASKS=()
OVERALL_FAILED=false

XCODE_STATUS="unknown"
HOMEBREW_STATUS="unknown"
HOMEBREW_CONFIG_STATUS="unknown"
BREW_UPDATE_STATUS="not-requested"
STYLE_PROFILE="default"

usage() {
  cat <<'EOF'
Usage: ./machine-setup.sh [options]

Installs missing Homebrew developer tooling on macOS.
Never force-overwrites existing installs.

Options:
  -h, --help       Show this help message and exit
  --color          Force colored output
  --no-color       Disable colored output
  --no-update      Skip `brew update`
  --cli-only       Install only CLI tools (formulas)
  --gui-only       Install only GUI apps (casks)
  --with-tmux      Also install tmux (default installs zellij instead)

Examples:
  ./machine-setup.sh
  ./machine-setup.sh --cli-only
  ./machine-setup.sh --no-update --no-color
  ./machine-setup.sh --color
  ./machine-setup.sh --with-tmux
EOF
}

for arg in "$@"; do
  case "$arg" in
    -h|--help)
      usage
      exit 0
      ;;
    --color)
      COLOR_MODE=always
      ;;
    --no-color)
      COLOR_MODE=never
      ;;
    --no-update)
      RUN_UPDATE=false
      ;;
    --cli-only)
      INSTALL_CASKS=false
      ;;
    --gui-only)
      INSTALL_FORMULAS=false
      ;;
    --with-tmux)
      INSTALL_TMUX=true
      ;;
    *)
      echo "Unknown option: $arg"
      echo
      usage
      exit 1
      ;;
  esac
done

if [[ "${OSTYPE:-}" != darwin* ]]; then
  echo "This script is intended for macOS only."
  exit 1
fi

use_color() {
  case "${COLOR_MODE}" in
    always)
      return 0
      ;;
    never)
      return 1
      ;;
  esac

  if [[ -n "${NO_COLOR:-}" ]]; then
    return 1
  fi

  if [[ "${TERM:-}" == "dumb" ]]; then
    return 1
  fi

  if [[ "${TERM_PROGRAM:-}" == "vscode" || -n "${COLORTERM:-}" ]]; then
    return 0
  fi

  if command -v tput >/dev/null 2>&1; then
    local colors
    colors="$(tput colors 2>/dev/null || echo 0)"
    [[ "${colors}" -ge 8 ]]
    return
  fi

  [[ -t 1 ]]
}

if use_color; then
  C_RESET=$'\033[0m'
  C_BOLD=$'\033[1m'
  C_BLUE=$'\033[1;34m'
  C_GREEN=$'\033[1;32m'
  C_YELLOW=$'\033[1;33m'
  C_RED=$'\033[1;31m'
  C_CYAN=$'\033[1;36m'
  C_MAGENTA=$'\033[1;35m'
else
  C_RESET=''
  C_BOLD=''
  C_BLUE=''
  C_GREEN=''
  C_YELLOW=''
  C_RED=''
  C_CYAN=''
  C_MAGENTA=''
fi

OMZ_HOME="${ZSH:-$HOME/.oh-my-zsh}"
OMZ_INSTALLED=false
if [[ -d "$OMZ_HOME" ]]; then
  OMZ_INSTALLED=true
fi

if [[ "$OMZ_INSTALLED" == true && -n "$C_RESET" ]]; then
  STYLE_PROFILE="oh-my-zsh"
  S_STEP="➜"
  S_OK="✓"
  S_SKIP="→"
  S_WARN="!"
  S_ERR="✗"
  S_INFO="ℹ"
  C_STEP="$C_MAGENTA"
  C_INFO="$C_CYAN"
else
  S_STEP=">"
  S_OK="ok"
  S_SKIP="skip"
  S_WARN="warn"
  S_ERR="error"
  S_INFO="info"
  C_STEP="$C_BLUE"
  C_INFO="$C_BLUE"
fi

# Professional, broadly supported emoji markers.
E_STEP="🔧"
E_OK="✅"
E_SKIP="⏭️"
E_WARN="⚠️"
E_ERR="❌"
E_INFO="ℹ️"
E_SYSTEM="🖥️"
E_CHECKS="✅"
E_WORKLOAD="📦"
E_SCORE="📊"
E_PRESERVE="🛡️"

log_step() {
  printf "\n%s%s %s%s %s\n" "$C_STEP" "$E_STEP" "$S_STEP" "$C_RESET" "$1"
}

log_ok() {
  printf "%s[%s%s%s]%s %s %s\n" "$C_GREEN" "$C_BOLD" "$S_OK" "$C_RESET" "$C_RESET" "$E_OK" "$1"
}

log_skip() {
  printf "%s[%s%s%s]%s %s %s\n" "$C_YELLOW" "$C_BOLD" "$S_SKIP" "$C_RESET" "$C_RESET" "$E_SKIP" "$1"
}

log_warn() {
  printf "%s[%s%s%s]%s %s %s\n" "$C_YELLOW" "$C_BOLD" "$S_WARN" "$C_RESET" "$C_RESET" "$E_WARN" "$1"
}

log_err() {
  printf "%s[%s%s%s]%s %s %s\n" "$C_RED" "$C_BOLD" "$S_ERR" "$C_RESET" "$C_RESET" "$E_ERR" "$1"
}

log_info() {
  printf "%s[%s%s%s]%s %s %s\n" "$C_INFO" "$C_BOLD" "$S_INFO" "$C_RESET" "$C_RESET" "$E_INFO" "$1"
}

print_divider() {
  printf "%s%s--------------------------------------------------%s\n" "$C_CYAN" "$C_BOLD" "$C_RESET"
}

print_section_title() {
  printf "%s%s%s%s\n" "$C_CYAN" "$C_BOLD" "$1" "$C_RESET"
}

paint_status() {
  local value="$1"
  case "$value" in
    installed|installed-now|configured-now|already-configured|updated|success)
      printf "%s%s%s" "$C_GREEN" "$value" "$C_RESET"
      ;;
    skipped|not-requested|unknown)
      printf "%s%s%s" "$C_YELLOW" "$value" "$C_RESET"
      ;;
    failed|invalid)
      printf "%s%s%s" "$C_RED" "$value" "$C_RESET"
      ;;
    *)
      printf "%s" "$value"
      ;;
  esac
}

print_kv() {
  local key="$1"
  local value="$2"
  printf "  %s%-22s%s %s\n" "$C_BLUE" "$key" "$C_RESET" "$value"
}

elapsed_seconds() {
  local now
  now="$(date +%s)"
  printf "%d" "$((now - START_EPOCH))"
}

format_duration() {
  local total="$1"
  local mins secs
  mins="$((total / 60))"
  secs="$((total % 60))"
  printf "%02dm:%02ds" "$mins" "$secs"
}

has_command() {
  command -v "$1" >/dev/null 2>&1
}

ensure_xcode_clt() {
  log_step "Checking Apple Command Line Tools"
  if xcode-select -p >/dev/null 2>&1; then
    log_skip "Apple Command Line Tools already installed"
    XCODE_STATUS="installed"
    return
  fi

  log_warn "Apple Command Line Tools not found. Triggering installer"
  xcode-select --install || true
  log_warn "Finish the installer dialog, then rerun this script if needed"
  XCODE_STATUS="installer-triggered"
}

ensure_homebrew() {
  log_step "Checking Homebrew"
  if has_command brew; then
    log_skip "Homebrew already installed"
    HOMEBREW_STATUS="installed"
  else
    log_step "Installing Homebrew"
    /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
    HOMEBREW_STATUS="installed-now"
  fi

  # Ensure brew is available in this shell session on both Intel and Apple Silicon.
  if [[ -x /opt/homebrew/bin/brew ]]; then
    eval "$(/opt/homebrew/bin/brew shellenv)"
  elif [[ -x /usr/local/bin/brew ]]; then
    eval "$(/usr/local/bin/brew shellenv)"
  fi

  if ! has_command brew; then
    log_err "Homebrew installation did not complete successfully"
    HOMEBREW_STATUS="failed"
    exit 1
  fi

  log_ok "Homebrew available: $(command -v brew)"
}

ensure_homebrew_configured() {
  log_step "Checking Homebrew shell configuration"

  local brew_bin
  local expected_line
  local zprofile

  brew_bin="$(command -v brew)"
  zprofile="${HOME}/.zprofile"
  expected_line="eval \"\$(${brew_bin} shellenv)\""

  if ! brew --prefix >/dev/null 2>&1; then
    log_err "Homebrew is installed but not configured correctly"
    HOMEBREW_CONFIG_STATUS="invalid"
    exit 1
  fi

  if [[ -f "$zprofile" ]] && grep -Fqs "$expected_line" "$zprofile"; then
    log_skip "Homebrew shellenv already configured in $zprofile"
    HOMEBREW_CONFIG_STATUS="already-configured"
  else
    {
      printf "\n# Added by machine-setup.sh\n"
      printf "%s\n" "$expected_line"
    } >> "$zprofile"
    log_ok "Added Homebrew shellenv to $zprofile (append-only, no overwrite)"
    HOMEBREW_CONFIG_STATUS="configured-now"
  fi

  eval "$("${brew_bin}" shellenv)"
}

is_formula_installed() {
  brew list --formula "$1" >/dev/null 2>&1
}

is_cask_installed() {
  brew list --cask "$1" >/dev/null 2>&1
}

app_exists() {
  local app_name="$1"
  [[ -d "/Applications/${app_name}.app" || -d "${HOME}/Applications/${app_name}.app" ]]
}

manual_app_exists_for_cask() {
  local cask="$1"
  case "$cask" in
    visual-studio-code)
      app_exists "Visual Studio Code"
      ;;
    iterm2)
      app_exists "iTerm"
      ;;
    warp)
      app_exists "Warp"
      ;;
    docker)
      app_exists "Docker"
      ;;
    raycast)
      app_exists "Raycast"
      ;;
    rectangle)
      app_exists "Rectangle"
      ;;
    maccy)
      app_exists "Maccy"
      ;;
    *)
      return 1
      ;;
  esac
}

install_formula() {
  local pkg="$1"
  if is_formula_installed "$pkg"; then
    log_skip "formula already installed: $pkg"
    SKIPPED_FORMULAS+=("$pkg")
  else
    log_step "installing formula: $pkg"
    if brew install "$pkg"; then
      log_ok "installed formula: $pkg"
      INSTALLED_FORMULAS+=("$pkg")
    else
      log_err "failed to install formula: $pkg"
      FAILED_FORMULAS+=("$pkg")
      OVERALL_FAILED=true
    fi
  fi
}

install_cask() {
  local pkg="$1"
  if is_cask_installed "$pkg"; then
    log_skip "cask already installed: $pkg"
    SKIPPED_CASKS+=("$pkg")
  elif manual_app_exists_for_cask "$pkg"; then
    log_skip "manual app install detected for cask: $pkg (leaving it untouched)"
    MANUAL_CASKS+=("$pkg")
  else
    log_step "installing cask: $pkg"
    if brew install --cask "$pkg"; then
      log_ok "installed cask: $pkg"
      INSTALLED_CASKS+=("$pkg")
    else
      log_err "failed to install cask: $pkg"
      FAILED_CASKS+=("$pkg")
      OVERALL_FAILED=true
    fi
  fi
}

print_list_by_name() {
  local label="$1"
  local array_name="$2"
  local -a items=()

  # macOS ships Bash 3.2 where set -u can fail on empty-array expansions.
  # Temporarily disable nounset only for this safe local expansion.
  set +u
  eval "items=(\"\${${array_name}[@]}\")"
  set -u

  printf "%s (%d):\n" "$label" "${#items[@]}"
  if [[ ${#items[@]} -eq 0 ]]; then
    printf "  - none\n"
    return
  fi

  local item
  for item in "${items[@]}"; do
    printf "  - %s\n" "$item"
  done
}

print_summary() {
  local brew_prefix
  local brew_version
  local macos_version
  local xcode_path
  local duration
  local formulas_total
  local casks_total
  local formulas_done
  local casks_done

  brew_prefix="$(brew --prefix 2>/dev/null || true)"
  brew_version="$(brew --version | head -n 1 2>/dev/null || true)"
  macos_version="$(sw_vers -productVersion 2>/dev/null || echo unknown)"
  xcode_path="$(xcode-select -p 2>/dev/null || echo not-configured)"
  duration="$(format_duration "$(elapsed_seconds)")"
  formulas_total="$(( ${#INSTALLED_FORMULAS[@]} + ${#SKIPPED_FORMULAS[@]} + ${#FAILED_FORMULAS[@]} ))"
  casks_total="$(( ${#INSTALLED_CASKS[@]} + ${#SKIPPED_CASKS[@]} + ${#MANUAL_CASKS[@]} + ${#FAILED_CASKS[@]} ))"
  formulas_done="$(( ${#INSTALLED_FORMULAS[@]} + ${#SKIPPED_FORMULAS[@]} + ${#FAILED_FORMULAS[@]} ))"
  casks_done="$(( ${#INSTALLED_CASKS[@]} + ${#SKIPPED_CASKS[@]} + ${#MANUAL_CASKS[@]} + ${#FAILED_CASKS[@]} ))"

  log_step "Machine Setup Summary"
  print_divider
  print_section_title "${E_SYSTEM} System"
  print_kv "Date" "$(date '+%Y-%m-%d %H:%M:%S %Z')"
  print_kv "Duration" "$duration"
  print_kv "macOS" "$macos_version"
  print_kv "Homebrew path" "$(command -v brew)"
  print_kv "Homebrew prefix" "${brew_prefix:-unknown}"
  print_kv "Homebrew version" "${brew_version:-unknown}"
  print_kv "Xcode CLT path" "$xcode_path"
  printf "\n"

  print_section_title "${E_CHECKS} Checks"
  print_kv "xcode-clt" "$(paint_status "$XCODE_STATUS")"
  print_kv "homebrew" "$(paint_status "$HOMEBREW_STATUS")"
  print_kv "homebrew-shellenv" "$(paint_status "$HOMEBREW_CONFIG_STATUS")"
  print_kv "brew-update" "$(paint_status "$BREW_UPDATE_STATUS")"
  printf "\n"

  print_section_title "${E_WORKLOAD} Workload"
  print_kv "formulas" "${formulas_done}/${formulas_total} processed"
  print_kv "casks" "${casks_done}/${casks_total} processed"
  printf "\n"

  print_section_title "${E_SCORE} Scoreboard"
  print_kv "formulas" "+${#INSTALLED_FORMULAS[@]} installed  =${#SKIPPED_FORMULAS[@]} existing  !${#FAILED_FORMULAS[@]} failed"
  print_kv "casks" "+${#INSTALLED_CASKS[@]} installed  =${#SKIPPED_CASKS[@]} managed  ~${#MANUAL_CASKS[@]} manual  !${#FAILED_CASKS[@]} failed"

  if [[ ${#MANUAL_CASKS[@]} -gt 0 ]]; then
    printf "\n"
    print_list_by_name "${E_PRESERVE} Manual apps preserved" "MANUAL_CASKS"
  fi

  if [[ ${#FAILED_FORMULAS[@]} -gt 0 || ${#FAILED_CASKS[@]} -gt 0 ]]; then
    printf "\n"
    print_list_by_name "Formulas failed" "FAILED_FORMULAS"
    print_list_by_name "Casks failed" "FAILED_CASKS"
  fi

  print_divider

  if [[ "$OVERALL_FAILED" == true ]]; then
    printf "%s%sSummary status:%s %s%s completed with failures%s\n" \
      "$C_RED" "$C_BOLD" "$C_RESET" "$C_RED" "$E_ERR" "$C_RESET"
  else
    printf "%s%sSummary status:%s %s%s success%s (no install failures)\n" \
      "$C_GREEN" "$C_BOLD" "$C_RESET" "$C_GREEN" "$E_OK" "$C_RESET"
  fi
}

ensure_xcode_clt
ensure_homebrew
ensure_homebrew_configured

log_info "Run mode: color=${COLOR_MODE}, style=${STYLE_PROFILE}, update=${RUN_UPDATE}, formulas=${INSTALL_FORMULAS}, casks=${INSTALL_CASKS}, tmux=${INSTALL_TMUX}"

if [[ "${RUN_UPDATE}" == true ]]; then
  log_step "Updating Homebrew metadata"
  if brew update; then
    BREW_UPDATE_STATUS="updated"
    log_ok "Homebrew metadata updated"
  else
    BREW_UPDATE_STATUS="failed"
    OVERALL_FAILED=true
    log_err "brew update failed"
  fi
else
  log_skip "Skipping brew update (--no-update)"
  BREW_UPDATE_STATUS="skipped"
fi

# Core CLI tools and developer utilities.
FORMULAS=(
  git
  gh
  fzf
  zoxide
  bat
  eza
  ripgrep
  htop
  jq
  asdf
  zellij
)

if [[ "${INSTALL_TMUX}" == true ]]; then
  FORMULAS+=(tmux)
fi

# GUI applications via Homebrew casks.
# VS Code is included as requested (Microsoft editor).
CASKS=(
  visual-studio-code
  iterm2
  warp
  docker
  raycast
  rectangle
  maccy
)

if [[ "${INSTALL_FORMULAS}" == true ]]; then
  log_step "Installing CLI formulas"
  local_idx=0
  total_formulas="${#FORMULAS[@]}"
  for pkg in "${FORMULAS[@]}"; do
    local_idx="$((local_idx + 1))"
    log_info "formula ${local_idx}/${total_formulas}: ${pkg}"
    install_formula "$pkg"
  done
fi

if [[ "${INSTALL_CASKS}" == true ]]; then
  log_step "Installing GUI casks"
  local_idx=0
  total_casks="${#CASKS[@]}"
  for pkg in "${CASKS[@]}"; do
    local_idx="$((local_idx + 1))"
    log_info "cask ${local_idx}/${total_casks}: ${pkg}"
    install_cask "$pkg"
  done
fi

# Helpful post-install step for fzf shell bindings.
if [[ -d "$(brew --prefix)/opt/fzf" ]]; then
  printf "\nRun this once to enable fzf keybindings/completion:\n"
  printf "  %s/opt/fzf/install\n" "$(brew --prefix)"
fi

log_step "Maintenance"
printf "You can update everything anytime with: brew update && brew upgrade\n"
printf "You can clean old versions with: brew cleanup\n"
printf "This script only installs missing packages; it does not force-overwrite existing installs.\n"
print_summary

printf "\n%sSetup complete.%s\n" "$C_GREEN" "$C_RESET"
printf "Tip for Apple Silicon Macs: Homebrew default prefix is /opt/homebrew\n"

if [[ "$OVERALL_FAILED" == true ]]; then
  exit 2
fi
