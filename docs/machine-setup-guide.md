# LeanForge Machine Setup Guide

## Quick Start

```sh
./install.sh
leanforge status
```

LeanForge ships as both:

- `leanforge` (Go binary, distribution-first)
- Python runtime (`uv run python -m mcp_server.server`) for fast iteration

For packaged releases, build artifacts with:

```sh
./scripts/build-release.sh 0.1.0
```

For prebuilt install (download-first):

```sh
LEANFORGE_RELEASE_BASE_URL="https://github.com/gautampachnanda101/leanforge/releases/download" \
./install.sh --use-prebuilt --version v0.1.0
```

For Homebrew tap install:

```sh
brew tap gautampachnanda101/homebrew-tap
brew install leanforge
```

Or:

```sh
brew install gautampachnanda101/homebrew-tap/leanforge
```

Installer shortcut (macOS):

```sh
./install.sh --use-homebrew-tap
```

If you use the release-triggered tap workflow, define repo secret
`HOMEBREW_TAP_TOKEN` with write access to `gautampachnanda101/homebrew-tap`.

## Common Modes

```sh
leanforge setup --no-update
leanforge setup --cli-only
leanforge setup --gui-only
leanforge quickstart --json
leanforge catalog
leanforge connector
leanforge renovate-scan
leanforge backstage-catalog --owner group:default/platform
leanforge prompt-pack --persona beginner
leanforge ui --port 8787 --open=false
leanforge ask "show git status"
leanforge git-commits --limit 20
leanforge search --query "TODO|FIXME"

# Direct script still available:
./machine-setup.sh --help
```

## MCP Tools Included

- machine_setup_help
- machine_setup_status
- run_machine_setup
- git_status
- git_recent_commits
- git_show_commit
- git_file_history
- git_blame
- repo_fast_search
- repo_quality_intelligence
- engineering_stack_intelligence
- renovate_scanner
- backstage_catalog_generator
- quality_model_catalog
- connector_capability_catalog
- assistant_connection_guide

## UI Dashboard

Run:

```sh
leanforge ui --port 8787 --open=false
```

The dashboard includes:

- `assistant_connection_guide` cards and startup prompts
- `engineering_stack_intelligence` score, free-only gate, and recommendations
- quality findings and recommendation drilldowns
- Renovate scanner coverage and template output
- Backstage catalog generator preview (`catalog-info.yaml`)

## Repo Quality Intelligence

Use LeanForge quality intelligence to audit repo readiness for the modern AI era:

```sh
leanforge quality
```

Natural language examples:

- `leanforge ask "analyze repo quality and tell me top risks"`
- In Copilot Chat: "Use leanforge-global and run repo quality intelligence"

Extended `leanforge ask` examples:

- `leanforge ask "show git status"`
- `leanforge ask "show recent commits from this repo"`
- `leanforge ask "show commit details for HEAD"`
- `leanforge ask "search for machine_setup_status in this repo"`
- `leanforge ask "find TODO and FIXME in source files"`
- `leanforge ask "analyze repo quality and list top risks"`
- `leanforge ask "check engineering stack readiness"`
- `leanforge ask "run renovate scanner"`
- `leanforge ask "generate backstage catalog"`
- `leanforge ask "show quality model and language/cloud coverage"`
- `leanforge ask "I am a new user, give me a quickstart plan"`
- `leanforge ask "show connector guide for Cursor and Copilot"`
- `leanforge ask "show all LeanForge capabilities"`
- `leanforge ask "help me decide what to run first for onboarding"`

Persona-based prompt templates are in `docs/prompt-pack.md`.
You can also print them directly from CLI via `leanforge prompt-pack`.

## Assistant-Agnostic Connector Pattern

Use LeanForge as a common layer across AI assistants and CLI tools.

Recommended execution order:

1. `machine_setup_status`
2. `git_status`
3. `git_recent_commits`
4. `repo_fast_search`
5. `repo_quality_intelligence`
6. `engineering_stack_intelligence`
7. `run_machine_setup` only when explicitly requested

## Global VS Code MCP Setup

```sh
./scripts/install-vscode-global-mcp.sh
```

This registers server name `leanforge-global` in user-level VS Code MCP config.

## Copilot Prompt Template

```text
Use the global LeanForge MCP server (leanforge-global) with a safe, low-token workflow.

Goals:
1. Check status first.
2. Use fast search and git tools before broad scans.
3. Run machine setup only with minimum required scope.
4. Keep output concise and action-oriented.

Execution order:
1. machine_setup_status
2. git_status and git_recent_commits
3. repo_fast_search for targeted code/docs lookup
4. run_machine_setup only when explicitly needed

Constraints:
- Do not uninstall tools unless explicitly requested.
- Preserve manual app installs.
- Prefer short, bounded output.
```
