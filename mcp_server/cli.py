from __future__ import annotations

import argparse
import json
import sys

from mcp_server import server


def _print_result(result: dict[str, object]) -> None:
    ok = bool(result.get("ok", True))
    prefix = "OK" if ok else "FAIL"
    command = result.get("command")
    if isinstance(command, str) and command:
        print(f"[{prefix}] {command}")
    stdout = result.get("stdout")
    stderr = result.get("stderr")
    if isinstance(stdout, str) and stdout.strip():
        print(stdout.strip())
    if isinstance(stderr, str) and stderr.strip():
        print(stderr.strip(), file=sys.stderr)


def _ask(question: str, repo_path: str | None) -> dict[str, object]:
    q = question.lower()

    if (
        "quality" in q
        or "health" in q
        or "intelligence" in q
        or "multicloud" in q
        or "multi cloud" in q
        or "multilanguage" in q
        or "multi language" in q
        or "portable" in q
    ):
        quality = server.repo_quality_intelligence(repo_path=repo_path, include_recommendations=True)
        return {
            "ok": True,
            "command": "repo_quality_intelligence",
            "stdout": json.dumps(quality, indent=2),
            "stderr": "",
        }
    if (
        "renovate" in q
        or "sonar" in q
        or "trivy" in q
        or "zap" in q
        or "owasp" in q
        or "dast" in q
    ):
        stack = server.engineering_stack_intelligence(repo_path=repo_path, include_recommendations=True)
        return {
            "ok": True,
            "command": "engineering_stack_intelligence",
            "stdout": json.dumps(stack, indent=2),
            "stderr": "",
        }
    if "blame" in q:
        return server.git_blame(file_path="README.md", repo_path=repo_path, start_line=1, end_line=60)
    if "impact" in q and "symbol" in q:
        tokens = question.split()
        symbol = next((t for t in tokens if t.isidentifier()), "main")
        result = server.code_intelligence_impact(symbol=symbol, repo_path=repo_path)
        return {
            "ok": True,
            "command": "code_intelligence_impact",
            "stdout": json.dumps(result, indent=2),
            "stderr": "",
        }
    if "symbol" in q or "definition" in q or "references" in q:
        tokens = question.split()
        symbol = next((t for t in tokens if t.isidentifier()), "main")
        result = server.code_intelligence_find_symbol(symbol=symbol, repo_path=repo_path)
        return {
            "ok": True,
            "command": "code_intelligence_find_symbol",
            "stdout": json.dumps(result, indent=2),
            "stderr": "",
        }
    if "sourcegraph" in q or "code intelligence" in q or "cross file" in q:
        query = question.strip() or "TODO|FIXME"
        result = server.code_intelligence_query(query=query, repo_path=repo_path, max_results=120)
        return {
            "ok": True,
            "command": "code_intelligence_query",
            "stdout": json.dumps(result, indent=2),
            "stderr": "",
        }
    if (
        "connect" in q
        or "assistant" in q
        or "copilot" in q
        or "cursor" in q
        or "claude" in q
        or "aider" in q
        or "tool catalog" in q
        or "capabilities" in q
    ):
        guide = server.assistant_connection_guide()
        return {
            "ok": True,
            "command": "assistant_connection_guide",
            "stdout": json.dumps(guide, indent=2),
            "stderr": "",
        }
    if "recent" in q or "commits" in q or "history" in q:
        return server.git_recent_commits(repo_path=repo_path, limit=20)
    if "status" in q and "git" in q:
        return server.git_status(repo_path=repo_path)
    if "show commit" in q or "commit " in q:
        tokens = question.split()
        commit = next((t for t in tokens if len(t) >= 7 and all(c in "0123456789abcdef" for c in t.lower())), "HEAD")
        return server.git_show_commit(commit=commit, repo_path=repo_path, patch=False)
    if "search" in q or "find" in q:
        terms = question.replace("search", "").replace("find", "").strip()
        query = terms or "TODO|FIXME|function|class"
        return server.repo_fast_search(query=query, repo_path=repo_path, max_results=80)
    if "setup" in q or "install" in q:
        return server.machine_setup_help()

    status = server.machine_setup_status(repo_path=repo_path)
    commits = server.git_recent_commits(repo_path=repo_path, limit=8)
    return {
        "ok": bool(commits.get("ok", False)),
        "command": "leanforge ask",
        "stdout": "\n\n".join(
            [
                "LeanForge interpreted your request as: repository overview.",
                "Machine setup status:\n" + json.dumps(status, indent=2),
                "Recent commits:\n" + str(commits.get("stdout", "")),
            ]
        ),
        "stderr": str(commits.get("stderr", "")),
    }


def main() -> None:
    parser = argparse.ArgumentParser(prog="leanforge", description="LeanForge CLI")
    sub = parser.add_subparsers(dest="command", required=True)

    ask_parser = sub.add_parser("ask", help="Ask LeanForge in natural language")
    ask_parser.add_argument("question", type=str)
    ask_parser.add_argument("--repo", dest="repo_path", default=None)

    status_parser = sub.add_parser("status", help="Show machine setup status")
    status_parser.add_argument("--repo", dest="repo_path", default=None)

    quality_parser = sub.add_parser("quality", help="Show repo quality intelligence")
    quality_parser.add_argument("--repo", dest="repo_path", default=None)
    quality_parser.add_argument("--no-recommendations", action="store_true")
    quality_parser.add_argument("--allow-paid", action="store_true", help="Disable strict free-only gate")

    sub.add_parser("quality-model", help="Show portable quality model catalog")

    sub.add_parser("catalog", help="Show LeanForge connector capability catalog")

    sub.add_parser("connector", help="Show assistant integration guide")

    symbol_parser = sub.add_parser("symbol", help="Find symbol definitions/references")
    symbol_parser.add_argument("name", type=str)
    symbol_parser.add_argument("--repo", dest="repo_path", default=None)
    symbol_parser.add_argument("--max-results", type=int, default=120)

    impact_parser = sub.add_parser("impact", help="Estimate symbol impact radius")
    impact_parser.add_argument("name", type=str)
    impact_parser.add_argument("--repo", dest="repo_path", default=None)
    impact_parser.add_argument("--max-results", type=int, default=200)

    cquery_parser = sub.add_parser("code-query", help="Structured cross-file code query")
    cquery_parser.add_argument("query", type=str)
    cquery_parser.add_argument("--repo", dest="repo_path", default=None)
    cquery_parser.add_argument("--glob", dest="include_glob", default=None)
    cquery_parser.add_argument("--max-results", type=int, default=150)

    stack_parser = sub.add_parser(
        "stack",
        help="Show Renovate+SonarQube Community+Trivy+OWASP ZAP stack readiness",
    )
    stack_parser.add_argument("--repo", dest="repo_path", default=None)
    stack_parser.add_argument("--no-recommendations", action="store_true")
    stack_parser.add_argument("--allow-paid", action="store_true", help="Disable strict free-only gate")

    mcp_parser = sub.add_parser("mcp", help="Run MCP server")
    mcp_parser.add_argument("--stdio", action="store_true", help="Run default MCP stdio mode")

    setup_parser = sub.add_parser("setup", help="Run machine setup")
    setup_parser.add_argument("--no-update", action="store_true")
    setup_parser.add_argument("--cli-only", action="store_true")
    setup_parser.add_argument("--gui-only", action="store_true")
    setup_parser.add_argument("--with-tmux", action="store_true")

    args = parser.parse_args()

    if args.command == "ask":
        result = _ask(args.question, args.repo_path)
        _print_result(result)
        raise SystemExit(0 if bool(result.get("ok", False)) else 2)

    if args.command == "status":
        print(json.dumps(server.machine_setup_status(repo_path=args.repo_path), indent=2))
        raise SystemExit(0)

    if args.command == "quality":
        result = server.repo_quality_intelligence(
            repo_path=args.repo_path,
            include_recommendations=not bool(args.no_recommendations),
            strict_free_only=not bool(args.allow_paid),
        )
        print(json.dumps(result, indent=2))
        raise SystemExit(0)

    if args.command == "quality-model":
        print(json.dumps(server.quality_model_catalog(), indent=2))
        raise SystemExit(0)

    if args.command == "catalog":
        print(json.dumps(server.connector_capability_catalog(), indent=2))
        raise SystemExit(0)

    if args.command == "connector":
        print(json.dumps(server.assistant_connection_guide(), indent=2))
        raise SystemExit(0)

    if args.command == "symbol":
        print(
            json.dumps(
                server.code_intelligence_find_symbol(
                    symbol=args.name,
                    repo_path=args.repo_path,
                    max_results=args.max_results,
                ),
                indent=2,
            )
        )
        raise SystemExit(0)

    if args.command == "impact":
        print(
            json.dumps(
                server.code_intelligence_impact(
                    symbol=args.name,
                    repo_path=args.repo_path,
                    max_results=args.max_results,
                ),
                indent=2,
            )
        )
        raise SystemExit(0)

    if args.command == "code-query":
        print(
            json.dumps(
                server.code_intelligence_query(
                    query=args.query,
                    repo_path=args.repo_path,
                    include_glob=args.include_glob,
                    max_results=args.max_results,
                ),
                indent=2,
            )
        )
        raise SystemExit(0)

    if args.command == "stack":
        result = server.engineering_stack_intelligence(
            repo_path=args.repo_path,
            include_recommendations=not bool(args.no_recommendations),
            strict_free_only=not bool(args.allow_paid),
        )
        print(json.dumps(result, indent=2))
        raise SystemExit(0)

    if args.command == "setup":
        result = server.run_machine_setup(
            no_update=bool(args.no_update),
            cli_only=bool(args.cli_only),
            gui_only=bool(args.gui_only),
            with_tmux=bool(args.with_tmux),
        )
        _print_result(result)
        raise SystemExit(0 if bool(result.get("ok", False)) else 2)

    if args.command == "mcp":
        server.mcp.run()
        return


if __name__ == "__main__":
    main()
