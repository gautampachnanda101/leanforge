# LeanForge Prompt Pack (Persona-Based)

Use these prompts with any assistant that can call LeanForge tools (Copilot, Cursor, Claude Code, Aider, terminal wrappers).

## Shared Guardrail Prefix

Use this prefix before persona prompts when needed:

"Use LeanForge as the connector layer. Start with machine_setup_status, then git_status, git_recent_commits, repo_fast_search, and only then quality/stack analysis. Run run_machine_setup only if I explicitly request environment changes. Keep output concise and action-oriented."

## Beginner Developer

1. "I am new to this repo. Use LeanForge quickstart flow and explain each step in plain language."
2. "Use LeanForge to check git status and summarize what I should do first today."
3. "Search for TODO and FIXME with LeanForge, then prioritize the easiest starter tasks."
4. "Run LeanForge quality intelligence and explain the top 3 improvements for a junior dev."
5. "Show me how to verify setup safely before changing my machine."

## Tech Lead

1. "Use LeanForge quality and stack intelligence to produce top risks, ownership hints, and a 2-week action plan."
2. "Run LeanForge git insights and summarize delivery health signals from recent commits."
3. "Use LeanForge fast search to find hot spots around auth, payments, and migrations; provide risk notes."
4. "Generate a review checklist based on LeanForge findings for this sprint."
5. "Show a merge-readiness summary using quality signals and missing controls."

## DevOps / Platform Engineer

1. "Use LeanForge stack intelligence and return free-only hardening actions for Renovate, SonarQube Community, Trivy, and OWASP ZAP."
2. "Run LeanForge quality model catalog and map coverage to AWS, Azure, GCP, Kubernetes, and Terraform posture."
3. "Use LeanForge to identify missing CI, security, and editor standards, then propose rollout order."
4. "Search the repo for deployment, container, and IaC patterns and summarize operational gaps."
5. "Give me a safe machine setup plan for CLI-only mode with minimal changes."

## Engineering Manager (EM)

1. "Use LeanForge outputs to produce an executive summary: current maturity, key risks, and next milestones."
2. "Translate LeanForge quality findings into delivery impact: what might slow cycle time or increase rework."
3. "Provide a team onboarding checklist from LeanForge quickstart and quality recommendations."
4. "Show a monthly improvement plan with low, medium, and high effort items based on LeanForge insights."
5. "Create a communication-ready status update I can share with leadership from LeanForge signals."

## Assistant-Specific Quick Starters

- Copilot Chat:
  "Use leanforge-global and run machine_setup_status, git_status, git_recent_commits, repo_quality_intelligence. Summarize top 5 actions."
- Cursor:
  "Use LeanForge MCP tools in order: machine_setup_status, git_status, repo_fast_search, repo_quality_intelligence. Return concise JSON summary."
- Claude Code:
  "Use LeanForge as the capability layer and keep output bounded. Start with repo status, then quality and stack readiness."
- Aider / Terminal:
  "Run leanforge quickstart --json, then leanforge quality and leanforge stack. Summarize changes before any patching."

## Natural Language Invocation Examples (leanforge ask)

1. "show git status"
2. "show recent commits from this repo"
3. "show commit details for HEAD"
4. "search for machine_setup_status in this repo"
5. "find TODO and FIXME in source files"
6. "analyze repo quality and list top risks"
7. "check engineering stack readiness"
8. "show quality model and language/cloud coverage"
9. "I am a new user, give me a quickstart plan"
10. "show connector guide for Cursor and Copilot"
11. "show all LeanForge capabilities"
12. "help me decide what to run first for onboarding"
