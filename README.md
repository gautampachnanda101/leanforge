# LeanForge

LeanForge is an all-in-one local toolkit for:

- macOS machine setup
- git intelligence
- low-latency repo search
- MCP server integration for Copilot Chat and other AI coding tools

LeanForge is built as a connector-first layer for the AI era: one capability contract across
assistants (Copilot, Cursor, Claude Code, Aider) and terminal-first workflows.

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
LEANFORGE_RELEASE_BASE_URL="https://github.com/gautampachnanda101/leanforge/releases/download" \
./install.sh --use-prebuilt --version v0.1.0
```

If prebuilt download fails, installer falls back to local source build (unless `--prebuilt-only` is used).

### Homebrew Tap Install

If you publish LeanForge through a Homebrew tap, install with:

```sh
brew tap gautampachnanda101/homebrew-tap
brew install leanforge
```

Or install in one command:

```sh
brew install gautampachnanda101/homebrew-tap/leanforge
```

Installer shortcut (macOS):

```sh
./install.sh --use-homebrew-tap
```

For automated formula publishing via GitHub Actions, set repository secret
`HOMEBREW_TAP_TOKEN` with push access to `gautampachnanda101/homebrew-tap`.

Upgrade path:

```sh
brew update
brew upgrade leanforge
```

## Use LeanForge Binary

```sh
leanforge version
leanforge status
leanforge quality
leanforge stack
leanforge renovate-scan
leanforge backstage-catalog --owner group:default/platform
leanforge quality-model
leanforge catalog
leanforge connector
leanforge quickstart
leanforge prompt-pack
leanforge ui --port 8787
leanforge ask "show git status"
leanforge git-commits --limit 10
leanforge search --query "machine_setup_status"
```

## UI Dashboard (All Features Baked In)

Run:

```sh
leanforge ui --port 8787 --open=false
```

The dashboard now combines the full intelligence surface in one place:

- machine status and repo readiness
- quality score and finding drilldown
- `engineering_stack_intelligence` score, gate status, and actions
- `assistant_connection_guide` assistant-specific integration cards
- Renovate scanner ecosystems, policy checks, and starter template
- Backstage `catalog-info.yaml` generation preview
- capability catalog and raw JSON panel for debugging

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

## Connector-First Workflow (New Users)

```sh
leanforge quickstart --json
leanforge status
leanforge git-status
leanforge git-commits --limit 10
leanforge quality
leanforge stack
```

Use `leanforge connector` to see assistant-specific integration guidance.
Use `leanforge catalog` to inspect the full capability contract.
Use `docs/prompt-pack.md` for persona-based prompt templates.

## Natural Language Invocation Examples

```sh
leanforge ask "show git status"
leanforge ask "show recent commits from this repo"
leanforge ask "show commit details for HEAD"
leanforge ask "search for machine_setup_status in this repo"
leanforge ask "find TODO and FIXME in source files"
leanforge ask "analyze repo quality and list top risks"
leanforge ask "check engineering stack readiness"
leanforge ask "run renovate scanner"
leanforge ask "generate backstage catalog"
leanforge ask "show quality model and language/cloud coverage"
leanforge ask "I am a new user, give me a quickstart plan"
leanforge ask "show connector guide for Cursor and Copilot"
leanforge ask "show all LeanForge capabilities"
leanforge ask "help me decide what to run first for onboarding"
```

## Prompt Pack By Persona

Prompt templates for beginner developer, tech lead, DevOps/platform engineer,
and engineering manager are available in:

- `docs/prompt-pack.md`

CLI access:

```sh
leanforge prompt-pack
leanforge prompt-pack --persona beginner
leanforge prompt-pack --persona tech-lead
leanforge prompt-pack --persona devops
leanforge prompt-pack --persona em
leanforge prompt-pack --persona all --json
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

## Renovate Scanner And Backstage Catalog

LeanForge includes two additional modernization workflows:

- CLI: `leanforge renovate-scan`
- CLI: `leanforge backstage-catalog --owner group:default/platform`
- MCP tool: `renovate_scanner`
- MCP tool: `backstage_catalog_generator`

`renovate-scan` detects ecosystems, checks Renovate policy depth, and returns a
baseline config template for fast adoption.

`backstage-catalog` generates `catalog-info.yaml` content from repo metadata,
with owner/system/type/lifecycle controls for Backstage onboarding.

Additional connector MCP tools:

- `connector_capability_catalog` - unified CLI/MCP capability contract
- `assistant_connection_guide` - integration playbook for common assistants

The default stack posture is free-to-use from day one.

Strict free-only policy is enabled by default:

- `gate_passed=false` when paid-tool markers are detected without OSS-only posture
- quality/stack commands can opt out with `--allow-paid` when needed

## Build Release Artifacts

Create portable tarballs for macOS/Linux amd64/arm64:

```sh
./scripts/build-release.sh 0.1.0
```

Use semantic versioning for releases. Git tags should be `vX.Y.Z` (for example `v0.1.0`),
while `build-release.sh` accepts `X.Y.Z` or `vX.Y.Z`.

Artifacts are written to `dist/` with a `checksums.txt` file.
