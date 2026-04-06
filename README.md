# LeanForge

LeanForge is an all-in-one local toolkit for:

- macOS machine setup
- git intelligence
- low-latency repo search
- MCP server integration for Copilot Chat and other AI coding tools

Runtime model:

- Go binary for distribution and day-1 installability
- Python runtime for rapid MCP/AI iteration

## Contents

- `machine-setup.sh` - non-destructive macOS setup script
- `mcp_server/server.py` - MCP tools for setup, git, and repo search
- `scripts/install-vscode-global-mcp.sh` - register global MCP server in VS Code
- `docs/machine-setup-guide.md` - usage guide + Copilot prompt template
- `skills/machine-setup-assistant/SKILL.md` - assistant behavior guide

## Run MCP Server

```sh
uv run python -m mcp_server.server
```

## One-Command Install (macOS + Linux)

```sh
./install.sh
```

This installs prerequisites, builds the `leanforge` binary, syncs Python deps, and registers global VS Code MCP entry.

### Optional: Prebuilt Binary Install

If you host release artifacts, install from prebuilt binaries first:

```sh
LEANFORGE_RELEASE_BASE_URL="https://github.com/<owner>/<repo>/releases/download" \
./install.sh --use-prebuilt --version v0.1.0
```

If prebuilt download fails, installer falls back to local source build (unless `--prebuilt-only` is used).

## Use LeanForge Binary

```sh
leanforge version
leanforge status
leanforge quality
leanforge stack
leanforge quality-model
leanforge ui --port 8787
leanforge ask "show git status"
leanforge git-commits --limit 10
leanforge search --query "machine_setup_status"
```

CLI output is styled with cross-platform professional emoji and colorized logging.
Set `NO_COLOR=1` to disable colored output.

Homebrew-style log themes are available:

- `default` (balanced, Homebrew-like `==>` prefixes)
- `compact` (minimal emoji prefixes)
- `verbose` (timestamped level prefixes)

Set globally with `LEANFORGE_LOG_THEME=default|compact|verbose`
or per command with `--log-theme default|compact|verbose`.

## Install Global VS Code MCP Entry

```sh
./scripts/install-vscode-global-mcp.sh
```

## Repo Quality Intelligence

LeanForge includes a fast quality scorecard for modern AI-era repositories:

- CLI: `leanforge quality`
- MCP tool: `repo_quality_intelligence`
- MCP model catalog: `quality_model_catalog`

It scores essentials like CI, tests, lint config, onboarding docs, security basics,
editor standards, and AI/MCP integration, then returns prioritized recommendations.

From day one, the model is portable and reusable:

- top-50 language coverage detection (polyglot-friendly)
- multi-cloud posture detection (AWS, Azure, GCP, Kubernetes, Terraform)
- stable quality dimensions: maintainability, reliability, security,
  operability, delivery health, and AI readiness

## All-in-One Engineering Stack Intelligence

LeanForge also supports an integrated stack view inspired by:

- Renovate OSS (dependency automation)
- SonarQube Community (quality gate)
- Trivy OSS (SCA/IaC/container security)
- OWASP ZAP (DAST)

Use MCP tool `engineering_stack_intelligence` to get readiness score,
evidence, and prioritized actions to move from bootstrap to integrated posture.

The default stack posture is free-to-use from day one.

Strict free-only policy is enabled by default:

- `gate_passed=false` when paid-tool markers are detected without OSS-only posture
- quality/stack commands can opt out with `--allow-paid` when needed

## Build Release Artifacts

Create portable tarballs for macOS/Linux amd64/arm64:

```sh
./scripts/build-release.sh 0.1.0
```

Artifacts are written to `dist/` with a `checksums.txt` file.
