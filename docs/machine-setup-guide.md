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
LEANFORGE_RELEASE_BASE_URL="https://github.com/<owner>/<repo>/releases/download" \
./install.sh --use-prebuilt --version v0.1.0
```

## Common Modes

```sh
leanforge setup --no-update
leanforge setup --cli-only
leanforge setup --gui-only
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

## Repo Quality Intelligence

Use LeanForge quality intelligence to audit repo readiness for the modern AI era:

```sh
leanforge quality
```

Natural language examples:

- `leanforge ask "analyze repo quality and tell me top risks"`
- In Copilot Chat: "Use leanforge-global and run repo quality intelligence"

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
