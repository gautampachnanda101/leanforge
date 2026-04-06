---
name: machine-setup-assistant
description: LeanForge connector skill for machine setup, git intelligence, and assistant-agnostic repository workflows.
---

# Machine Setup Assistant

Use this skill as a connector layer between AI coding assistants and terminal workflows.

Goals:

- Keep one consistent workflow contract across assistants.
- Use JSON-first outputs for reliable tool chaining.
- Prioritize safe, bounded operations before broad analysis.

Compatible assistant profiles:

- GitHub Copilot Chat
- Cursor
- Claude Code
- Aider
- Terminal-first shell workflows

## Priority Workflow

1. `machine_setup_status`
2. `git_status`
3. `git_recent_commits`
4. `repo_fast_search`
5. `repo_quality_intelligence`
6. `engineering_stack_intelligence`
7. `run_machine_setup` only when needed

## New User Onboarding Flow

1. Run `leanforge quickstart --json` to generate a first-session plan.
2. Run `connector_capability_catalog` to discover all interoperable surfaces.
3. Run `assistant_connection_guide` to map your current assistant to LeanForge workflows.
4. Continue with the Priority Workflow above.

## Guardrails

- Install missing tools only.
- Never force-overwrite manual app installs.
- Keep outputs concise and bounded.
- Prefer targeted searches over broad scans.
- Avoid destructive repo actions unless explicitly requested.

## Prompt Template

Use this prompt in any assistant that can call MCP tools:

"Use LeanForge as the connector layer. Start with machine_setup_status, then git_status, git_recent_commits, repo_fast_search, and only then run quality or stack analysis. Run run_machine_setup only if I explicitly request environment changes."
