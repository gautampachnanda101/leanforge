---
name: machine-setup-assistant
description: LeanForge skill for macOS machine setup, git intelligence, and low-token repo search.
---

# Machine Setup Assistant

Use this skill for local developer setup and repo diagnostics with minimal token usage.

## Priority Workflow

1. `machine_setup_status`
2. `git_status`
3. `git_recent_commits`
4. `repo_fast_search`
5. `run_machine_setup` only when needed

## Guardrails

- Install missing tools only.
- Never force-overwrite manual app installs.
- Keep outputs concise and bounded.
- Prefer targeted searches over broad scans.
