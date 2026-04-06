from __future__ import annotations

import os
import shlex
import shutil
import subprocess
from pathlib import Path
from collections import Counter
from typing import Literal

try:
    from mcp.server.fastmcp import FastMCP
except Exception:  # pragma: no cover
    class FastMCP:  # type: ignore[override]
        def __init__(self, name: str) -> None:
            self.name = name

        def tool(self):
            def _decorator(fn):
                return fn

            return _decorator

        def run(self) -> None:
            raise RuntimeError("Install dependency 'mcp' to run LeanForge MCP server.")


mcp = FastMCP("leanforge")
REPO_ROOT = Path(__file__).resolve().parents[1]
MACHINE_SETUP_SCRIPT = REPO_ROOT / "machine-setup.sh"

TOP_50_LANGUAGES: list[str] = [
    "Python",
    "JavaScript",
    "TypeScript",
    "Java",
    "Go",
    "C",
    "C++",
    "C#",
    "Rust",
    "Kotlin",
    "Swift",
    "PHP",
    "Ruby",
    "Scala",
    "Dart",
    "Elixir",
    "Erlang",
    "Haskell",
    "Lua",
    "R",
    "Julia",
    "Perl",
    "Objective-C",
    "Shell",
    "PowerShell",
    "Groovy",
    "Clojure",
    "F#",
    "OCaml",
    "Nim",
    "Zig",
    "Solidity",
    "Apex",
    "ABAP",
    "Fortran",
    "COBOL",
    "Visual Basic .NET",
    "Assembly",
    "SQL",
    "PL/SQL",
    "T-SQL",
    "HTML",
    "CSS",
    "Sass",
    "YAML",
    "JSON",
    "TOML",
    "HCL",
    "Protocol Buffers",
    "Markdown",
]

LANGUAGE_EXTENSIONS: dict[str, tuple[str, ...]] = {
    "Python": (".py",),
    "JavaScript": (".js", ".mjs", ".cjs"),
    "TypeScript": (".ts", ".tsx"),
    "Java": (".java",),
    "Go": (".go",),
    "C": (".c", ".h"),
    "C++": (".cc", ".cpp", ".cxx", ".hpp", ".hh", ".hxx"),
    "C#": (".cs",),
    "Rust": (".rs",),
    "Kotlin": (".kt", ".kts"),
    "Swift": (".swift",),
    "PHP": (".php",),
    "Ruby": (".rb",),
    "Scala": (".scala",),
    "Dart": (".dart",),
    "Elixir": (".ex", ".exs"),
    "Erlang": (".erl", ".hrl"),
    "Haskell": (".hs",),
    "Lua": (".lua",),
    "R": (".r",),
    "Julia": (".jl",),
    "Perl": (".pl", ".pm"),
    "Objective-C": (".m", ".mm"),
    "Shell": (".sh", ".bash", ".zsh"),
    "PowerShell": (".ps1", ".psm1"),
    "Groovy": (".groovy",),
    "Clojure": (".clj", ".cljs"),
    "F#": (".fs", ".fsi", ".fsx"),
    "OCaml": (".ml", ".mli"),
    "Nim": (".nim",),
    "Zig": (".zig",),
    "Solidity": (".sol",),
    "Apex": (".cls", ".trigger"),
    "ABAP": (".abap",),
    "Fortran": (".f", ".f90", ".f95"),
    "COBOL": (".cob", ".cbl"),
    "Visual Basic .NET": (".vb",),
    "Assembly": (".asm", ".s"),
    "SQL": (".sql",),
    "PL/SQL": (".pls", ".pkb", ".pks"),
    "T-SQL": (".tsql",),
    "HTML": (".html", ".htm"),
    "CSS": (".css",),
    "Sass": (".scss", ".sass"),
    "YAML": (".yaml", ".yml"),
    "JSON": (".json",),
    "TOML": (".toml",),
    "HCL": (".hcl", ".tf", ".tfvars"),
    "Protocol Buffers": (".proto",),
    "Markdown": (".md",),
}

IGNORED_DIRS = {
    ".git",
    ".venv",
    "venv",
    "node_modules",
    "dist",
    "build",
    ".next",
    "coverage",
    "target",
    "vendor",
    "__pycache__",
}


def _truncate_text(value: str, limit: int = 20000) -> str:
    if len(value) <= limit:
        return value
    keep = limit // 2
    return f"{value[:keep]}\n\n...[truncated]...\n\n{value[-keep:]}"


def _resolve_repo(repo_path: str | None) -> Path:
    repo = Path(repo_path).expanduser().resolve() if repo_path else REPO_ROOT
    if not repo.exists() or not repo.is_dir():
        raise ValueError(f"Invalid repository path: {repo}")
    return repo


def _run_cmd(
    cmd: list[str],
    repo_path: str | None = None,
    timeout_seconds: int = 20,
    max_output_chars: int = 20000,
    require_git: bool = False,
) -> dict[str, str | int | bool]:
    try:
        repo = _resolve_repo(repo_path)
    except ValueError as exc:
        return {
            "ok": False,
            "exit_code": 2,
            "command": "",
            "stdout": "",
            "stderr": str(exc),
        }

    if require_git and not (repo / ".git").exists():
        return {
            "ok": False,
            "exit_code": 2,
            "command": "",
            "stdout": "",
            "stderr": f"Not a git repository: {repo}",
        }

    proc = subprocess.run(
        cmd,
        cwd=repo,
        text=True,
        capture_output=True,
        timeout=max(5, min(timeout_seconds, 120)),
        check=False,
        env={**os.environ, "TERM": os.environ.get("TERM", "xterm-256color")},
    )
    return {
        "ok": proc.returncode == 0,
        "exit_code": proc.returncode,
        "repo_path": str(repo),
        "command": shlex.join(cmd),
        "stdout": _truncate_text(proc.stdout, limit=max_output_chars),
        "stderr": _truncate_text(proc.stderr, limit=max_output_chars),
    }


def _run_machine_setup(args: list[str], timeout_seconds: int = 1800) -> dict[str, str | int | bool]:
    if not MACHINE_SETUP_SCRIPT.exists():
        return {
            "ok": False,
            "exit_code": 127,
            "command": str(MACHINE_SETUP_SCRIPT),
            "stdout": "",
            "stderr": f"machine setup script not found: {MACHINE_SETUP_SCRIPT}",
        }
    return _run_cmd(
        [str(MACHINE_SETUP_SCRIPT), *args],
        repo_path=str(REPO_ROOT),
        timeout_seconds=max(30, min(timeout_seconds, 7200)),
        max_output_chars=50000,
    )


def _command_exists(name: str) -> bool:
    return shutil.which(name) is not None


def _collect_repo_files(repo: Path, max_files: int = 15000) -> list[Path]:
    files: list[Path] = []
    for root, dirs, filenames in os.walk(repo):
        dirs[:] = [d for d in dirs if d not in IGNORED_DIRS]
        for name in filenames:
            files.append(Path(root) / name)
            if len(files) >= max_files:
                return files
    return files


def _detect_languages(repo: Path, max_languages: int = 50) -> list[dict[str, object]]:
    ext_to_lang: dict[str, str] = {}
    for lang, extensions in LANGUAGE_EXTENSIONS.items():
        for ext in extensions:
            ext_to_lang[ext] = lang

    counts: Counter[str] = Counter()
    for file_path in _collect_repo_files(repo):
        ext = file_path.suffix.lower()
        lang = ext_to_lang.get(ext)
        if lang:
            counts[lang] += 1

    total = sum(counts.values())
    if total == 0:
        return []

    top = counts.most_common(max(1, min(max_languages, 50)))
    return [
        {
            "language": lang,
            "files": file_count,
            "share_percent": round((file_count / total) * 100.0, 2),
        }
        for lang, file_count in top
    ]


def _detect_cloud_posture(repo: Path) -> dict[str, object]:
    all_files = [str(p.relative_to(repo)).lower() for p in _collect_repo_files(repo)]
    joined = "\n".join(all_files)

    aws = any(token in joined for token in ["aws", "cloudformation", "sam", "cdk"])
    azure = any(token in joined for token in ["azure", "bicep", "azure-pipelines"])
    gcp = any(token in joined for token in ["gcp", "google", "cloudbuild", "gke"])
    k8s = any(token in joined for token in ["k8s", "kubernetes", "helm", "chart.yaml"])
    terraform = any(path.endswith(".tf") for path in all_files)

    providers = [provider for provider, present in [("aws", aws), ("azure", azure), ("gcp", gcp)] if present]
    posture = "cloud-agnostic"
    if len(providers) >= 2:
        posture = "multi-cloud"
    elif len(providers) == 1:
        posture = "single-cloud"

    return {
        "posture": posture,
        "providers": providers,
        "kubernetes_detected": k8s,
        "terraform_detected": terraform,
    }


def _engineering_stack_intelligence(
    repo: Path,
    include_actions: bool = True,
    strict_free_only: bool = True,
) -> dict[str, object]:
    def has_any(paths: list[str]) -> bool:
        return any((repo / p).exists() for p in paths)

    tools = [
        {
            "id": "renovate",
            "configured": has_any(
                [
                    "renovate.json",
                    "renovate.json5",
                    ".renovaterc",
                    ".renovaterc.json",
                    ".github/renovate.json",
                ]
            ),
            "installed": _command_exists("renovate"),
            "weight": 25,
            "purpose": "dependency freshness and automated update governance",
            "action": "Add Renovate config and schedule policy with guarded auto-merge rules.",
        },
        {
            "id": "sonar_community",
            "configured": has_any(["sonar-project.properties", ".sonarcloud.properties"]),
            "installed": _command_exists("sonar-scanner"),
            "weight": 25,
            "purpose": "code quality and maintainability gate",
            "action": "Add SonarQube Community config and enforce PR quality gate in CI.",
        },
        {
            "id": "trivy",
            "configured": has_any([".trivyignore", "trivy.yaml", ".trivy.yaml"]),
            "installed": _command_exists("trivy"),
            "weight": 25,
            "purpose": "SCA, IaC, and container vulnerability scanning",
            "action": "Add Trivy baseline config and run FS/IaC/image scans in CI.",
        },
        {
            "id": "owasp_zap",
            "configured": has_any(
                [
                    "zap.yaml",
                    "zap.yml",
                    ".zap/rules.tsv",
                    "security/dast/zap.yaml",
                    "security/dast/zap.yml",
                ]
            ),
            "installed": _command_exists("zap.sh") or _command_exists("zaproxy"),
            "weight": 25,
            "purpose": "free DAST posture for web/API attack-surface validation",
            "action": "Define OWASP ZAP DAST profile (auth flow, scope, exclusions) and run scheduled scans.",
        },
    ]

    paid_markers = {
        "burpsuite": ["burp.config", "burp.json", "security/dast/burp.config", "security/dast/burp.json"],
        "snyk": [".snyk", ".github/workflows/snyk.yml", ".github/workflows/snyk.yaml"],
        "checkmarx": ["checkmarx.yml", "checkmarx.yaml", ".checkmarx"],
        "veracode": ["veracode.yml", "veracode.yaml", ".veracode"],
        "blackduck": ["blackduck.yml", "blackduck.yaml", ".blackduck"],
    }
    gate_violations: list[dict[str, str]] = []
    for tool_name, markers in paid_markers.items():
        for marker in markers:
            if (repo / marker).exists():
                gate_violations.append(
                    {
                        "tool": tool_name,
                        "evidence": marker,
                        "required_oss_fallback": "renovate+sonarqube-community+trivy+owasp-zap",
                    }
                )
                break

    earned = 0
    recommendations: list[dict[str, str]] = []
    findings: list[dict[str, object]] = []
    for tool in tools:
        configured = bool(tool["configured"])
        installed = bool(tool["installed"])
        if configured and installed:
            earned += int(tool["weight"])
        elif include_actions:
            recommendations.append({"id": str(tool["id"]), "action": str(tool["action"])})

        findings.append(
            {
                "id": tool["id"],
                "configured": configured,
                "installed": installed,
                "ready": configured and installed,
                "weight": tool["weight"],
                "purpose": tool["purpose"],
            }
        )

    score = int(round(earned))
    maturity = "integrated" if score >= 85 else "partial" if score >= 50 else "bootstrap"
    gate_passed = (len(gate_violations) == 0) or (not strict_free_only)

    if strict_free_only and include_actions and gate_violations:
        recommendations.append(
            {
                "id": "free_only_gate",
                "action": "Paid security/quality markers detected. Add or retain OSS fallback stack and remove paid-only coupling.",
            }
        )

    return {
        "stack": "renovate+sonarqube-community+trivy+owasp-zap",
        "license_policy": "free-to-use",
        "strict_free_only": strict_free_only,
        "gate_passed": gate_passed,
        "gate_violations": gate_violations,
        "score": score,
        "maturity": maturity,
        "findings": findings,
        "recommendations": recommendations,
    }


def _score_dimension(items: list[tuple[bool, int]]) -> int:
    max_points = sum(weight for _, weight in items)
    if max_points <= 0:
        return 0
    earned = sum(weight for passed, weight in items if passed)
    return int(round((earned / max_points) * 100.0))


def _portable_quality_dimensions(repo: Path, checks_state: dict[str, bool]) -> list[dict[str, object]]:
    cloud = _detect_cloud_posture(repo)

    dimensions = [
        {
            "name": "maintainability",
            "score": _score_dimension(
                [
                    (checks_state.get("readme", False), 2),
                    (checks_state.get("lint_config", False), 2),
                    (checks_state.get("developer_onboarding", False), 1),
                    (checks_state.get("automation_scripts", False), 1),
                ]
            ),
        },
        {
            "name": "reliability",
            "score": _score_dimension(
                [
                    (checks_state.get("tests", False), 3),
                    (checks_state.get("ci_workflow", False), 2),
                ]
            ),
        },
        {
            "name": "security",
            "score": _score_dimension(
                [
                    (checks_state.get("security_basics", False), 3),
                    (checks_state.get("gitignore", False), 2),
                    (checks_state.get("ci_workflow", False), 1),
                ]
            ),
        },
        {
            "name": "operability",
            "score": _score_dimension(
                [
                    (bool(cloud.get("terraform_detected", False)), 2),
                    (bool(cloud.get("kubernetes_detected", False)), 2),
                    (checks_state.get("developer_onboarding", False), 1),
                ]
            ),
        },
        {
            "name": "delivery_health",
            "score": _score_dimension(
                [
                    (checks_state.get("ci_workflow", False), 3),
                    (checks_state.get("python_or_node_or_go_project", False), 2),
                    (checks_state.get("tests", False), 2),
                ]
            ),
        },
        {
            "name": "ai_readiness",
            "score": _score_dimension(
                [
                    (checks_state.get("mcp_or_ai_integration", False), 3),
                    (checks_state.get("editor_standards", False), 2),
                    (checks_state.get("developer_onboarding", False), 1),
                ]
            ),
        },
    ]
    return dimensions


def _repo_quality_intelligence(
    repo: Path,
    include_recommendations: bool,
    strict_free_only: bool,
) -> dict[str, object]:
    checks: list[tuple[str, bool, int, str]] = []

    def has(path: str) -> bool:
        return (repo / path).exists()

    checks.extend(
        [
            ("readme", has("README.md"), 10, "Add a clear README with quick start and architecture overview."),
            ("license", has("LICENSE"), 6, "Add an explicit license to clarify usage rights."),
            ("gitignore", has(".gitignore"), 6, "Add .gitignore to avoid committing local artifacts/secrets."),
            (
                "ci_workflow",
                (repo / ".github" / "workflows").exists(),
                10,
                "Add CI workflows for lint/test/build validation on each PR.",
            ),
            (
                "tests",
                has("tests") or has("test") or has("__tests__"),
                12,
                "Add automated tests and run them in CI.",
            ),
            (
                "python_or_node_or_go_project",
                has("pyproject.toml") or has("package.json") or has("go.mod"),
                10,
                "Add a project manifest (pyproject.toml/package.json/go.mod).",
            ),
            (
                "lint_config",
                has("pyproject.toml") or has(".ruff.toml") or has(".eslintrc") or has(".eslintrc.js"),
                8,
                "Add linting config and enforce quality checks pre-merge.",
            ),
            (
                "mcp_or_ai_integration",
                (repo / "mcp_server").exists() or has(".vscode/mcp.json"),
                8,
                "Add MCP tool endpoints for AI-native workflows.",
            ),
            (
                "developer_onboarding",
                has("docs") and (has("docs/quickstart.md") or has("docs/machine-setup-guide.md")),
                8,
                "Add quickstart docs for onboarding in under 5 minutes.",
            ),
            (
                "automation_scripts",
                has("scripts"),
                6,
                "Add scripts/ for repeatable local and CI automation.",
            ),
            (
                "security_basics",
                has(".env.sample") or has(".env.example") or has("SECURITY.md"),
                8,
                "Add env templates and security guidance to reduce secret leakage risk.",
            ),
            (
                "editor_standards",
                (repo / ".vscode" / "settings.json").exists(),
                8,
                "Add shared editor settings to standardize team experience.",
            ),
            (
                "renovate_config",
                (repo / "renovate.json").exists()
                or (repo / "renovate.json5").exists()
                or (repo / ".renovaterc").exists(),
                6,
                "Add Renovate configuration for dependency hygiene and safe auto-updates.",
            ),
            (
                "sonar_config",
                (repo / "sonar-project.properties").exists() or (repo / ".sonarcloud.properties").exists(),
                6,
                "Add SonarQube Community settings and connect quality gate in CI.",
            ),
            (
                "trivy_config",
                (repo / ".trivyignore").exists() or (repo / "trivy.yaml").exists() or (repo / ".trivy.yaml").exists(),
                6,
                "Add Trivy config and run vulnerability scans across code, IaC, and images.",
            ),
            (
                "dast_profile_free",
                (repo / "zap.yaml").exists()
                or (repo / "zap.yml").exists()
                or (repo / ".zap" / "rules.tsv").exists()
                or (repo / "security" / "dast" / "zap.yaml").exists(),
                6,
                "Add OWASP ZAP DAST profile with authenticated scan scope for web/API surfaces.",
            ),
        ]
    )

    max_points = sum(item[2] for item in checks)
    earned = sum(weight for _, ok, weight, _ in checks if ok)
    score = int(round((earned / max_points) * 100)) if max_points else 0

    checks_state = {key: ok for key, ok, _, _ in checks}
    detected_languages = _detect_languages(repo, max_languages=50)
    cloud_posture = _detect_cloud_posture(repo)
    portable_dimensions = _portable_quality_dimensions(repo, checks_state=checks_state)
    stack_intelligence = _engineering_stack_intelligence(
        repo,
        include_actions=include_recommendations,
        strict_free_only=strict_free_only,
    )

    findings = [
        {
            "id": key,
            "passed": ok,
            "weight": weight,
            "impact": "high" if weight >= 10 else "medium" if weight >= 8 else "low",
        }
        for key, ok, weight, _ in checks
    ]

    recommendations: list[dict[str, str]] = []
    if include_recommendations:
        for key, ok, _, action in checks:
            if not ok:
                recommendations.append({"id": key, "action": action})

    maturity = "elite" if score >= 90 else "strong" if score >= 75 else "developing" if score >= 55 else "early"

    return {
        "repo_path": str(repo),
        "model_version": "leanforge-portable-v1",
        "portable_concepts": {
            "dimensions": [
                "maintainability",
                "reliability",
                "security",
                "operability",
                "delivery_health",
                "ai_readiness",
            ],
            "top_languages_supported": len(TOP_50_LANGUAGES),
            "multi_cloud_ready": True,
        },
        "score": score,
        "maturity": maturity,
        "checks_passed": sum(1 for _, ok, _, _ in checks if ok),
        "checks_total": len(checks),
        "portable_dimensions": portable_dimensions,
        "detected_languages": detected_languages,
        "cloud_posture": cloud_posture,
        "engineering_stack_intelligence": stack_intelligence,
        "findings": findings,
        "recommendations": recommendations,
    }


@mcp.tool()
def machine_setup_help() -> dict[str, str | int | bool]:
    """Return machine setup options/help."""
    return _run_machine_setup(["--help"], timeout_seconds=30)


@mcp.tool()
def machine_setup_status(repo_path: str | None = None) -> dict[str, str | bool]:
    """Check setup script and common prerequisites."""
    repo = _resolve_repo(repo_path)
    script = repo / "machine-setup.sh"
    brew = subprocess.run(
        ["sh", "-lc", "command -v brew || true"],
        cwd=repo,
        text=True,
        capture_output=True,
        timeout=10,
        check=False,
    ).stdout.strip()
    oh_my_zsh_home = os.environ.get("ZSH", str(Path.home() / ".oh-my-zsh"))
    return {
        "repo_path": str(repo),
        "script_path": str(script),
        "script_exists": str(script.exists()).lower(),
        "script_executable": str(os.access(script, os.X_OK) if script.exists() else False).lower(),
        "brew_installed": str(bool(brew)).lower(),
        "brew_path": brew,
        "oh_my_zsh_installed": str(Path(oh_my_zsh_home).exists()).lower(),
        "oh_my_zsh_path": oh_my_zsh_home,
    }


@mcp.tool()
def run_machine_setup(
    color: Literal["auto", "always", "never"] = "auto",
    no_update: bool = False,
    cli_only: bool = False,
    gui_only: bool = False,
    with_tmux: bool = False,
    timeout_seconds: int = 1800,
) -> dict[str, str | int | bool]:
    """Run machine setup script with safe options."""
    if cli_only and gui_only:
        return {
            "ok": False,
            "exit_code": 2,
            "command": "",
            "stdout": "",
            "stderr": "Invalid options: cli_only and gui_only cannot both be true.",
        }

    args: list[str] = []
    if color == "always":
        args.append("--color")
    elif color == "never":
        args.append("--no-color")
    if no_update:
        args.append("--no-update")
    if cli_only:
        args.append("--cli-only")
    if gui_only:
        args.append("--gui-only")
    if with_tmux:
        args.append("--with-tmux")
    return _run_machine_setup(args, timeout_seconds=timeout_seconds)


@mcp.tool()
def git_status(repo_path: str | None = None) -> dict[str, str | int | bool]:
    """Get concise git status."""
    return _run_cmd(
        ["git", "status", "--short", "--branch"],
        repo_path=repo_path,
        timeout_seconds=10,
        max_output_chars=12000,
        require_git=True,
    )


@mcp.tool()
def git_recent_commits(
    repo_path: str | None = None,
    limit: int = 20,
    path: str | None = None,
) -> dict[str, str | int | bool]:
    """Get recent commits; optionally scope to a path."""
    safe_limit = max(1, min(limit, 100))
    cmd = [
        "git",
        "log",
        f"--max-count={safe_limit}",
        "--date=iso",
        "--pretty=format:%H%x09%ad%x09%an%x09%s",
    ]
    if path:
        cmd.extend(["--", path])
    return _run_cmd(cmd, repo_path=repo_path, timeout_seconds=15, require_git=True)


@mcp.tool()
def git_show_commit(
    commit: str,
    repo_path: str | None = None,
    patch: bool = False,
) -> dict[str, str | int | bool]:
    """Get commit details, optionally including patch output."""
    cmd = ["git", "show", "--stat", "--format=fuller", commit]
    if not patch:
        cmd.insert(2, "--no-patch")
    return _run_cmd(
        cmd,
        repo_path=repo_path,
        timeout_seconds=25,
        max_output_chars=50000,
        require_git=True,
    )


@mcp.tool()
def git_file_history(
    file_path: str,
    repo_path: str | None = None,
    limit: int = 30,
) -> dict[str, str | int | bool]:
    """Get commit history for a file."""
    safe_limit = max(1, min(limit, 100))
    cmd = [
        "git",
        "log",
        "--follow",
        f"--max-count={safe_limit}",
        "--date=iso",
        "--pretty=format:%H%x09%ad%x09%an%x09%s",
        "--",
        file_path,
    ]
    return _run_cmd(cmd, repo_path=repo_path, timeout_seconds=20, require_git=True)


@mcp.tool()
def git_blame(
    file_path: str,
    repo_path: str | None = None,
    start_line: int = 1,
    end_line: int = 80,
) -> dict[str, str | int | bool]:
    """Get blame output for a file line range."""
    start = max(1, start_line)
    end = max(start, end_line)
    cmd = ["git", "blame", "-L", f"{start},{end}", "--", file_path]
    return _run_cmd(cmd, repo_path=repo_path, timeout_seconds=20, require_git=True)


@mcp.tool()
def repo_fast_search(
    query: str,
    repo_path: str | None = None,
    include_glob: str | None = None,
    max_results: int = 100,
) -> dict[str, str | int | bool]:
    """Fast repo search using ripgrep (rg)."""
    safe_limit = max(1, min(max_results, 500))
    cmd = ["rg", "-n", "--no-heading", "--smart-case", "--max-count", str(safe_limit), query]
    if include_glob:
        cmd.extend(["-g", include_glob])
    return _run_cmd(cmd, repo_path=repo_path, timeout_seconds=10, max_output_chars=40000)


@mcp.tool()
def repo_quality_intelligence(
    repo_path: str | None = None,
    include_recommendations: bool = True,
    strict_free_only: bool = True,
) -> dict[str, object]:
    """Return a fast quality intelligence scorecard for a repository."""
    repo = _resolve_repo(repo_path)
    return _repo_quality_intelligence(
        repo,
        include_recommendations=include_recommendations,
        strict_free_only=strict_free_only,
    )


@mcp.tool()
def engineering_stack_intelligence(
    repo_path: str | None = None,
    include_recommendations: bool = True,
    strict_free_only: bool = True,
) -> dict[str, object]:
    """Assess all-in-one free stack readiness: Renovate, SonarQube Community, Trivy, OWASP ZAP."""
    repo = _resolve_repo(repo_path)
    return _engineering_stack_intelligence(
        repo,
        include_actions=include_recommendations,
        strict_free_only=strict_free_only,
    )


@mcp.tool()
def quality_model_catalog() -> dict[str, object]:
    """Return portable quality model metadata (dimensions, language coverage, cloud focus)."""
    return {
        "model_version": "leanforge-portable-v1",
        "portable_dimensions": [
            "maintainability",
            "reliability",
            "security",
            "operability",
            "delivery_health",
            "ai_readiness",
        ],
        "language_support": {
            "count": len(TOP_50_LANGUAGES),
            "languages": TOP_50_LANGUAGES,
        },
        "cloud_support": ["aws", "azure", "gcp", "kubernetes", "terraform"],
        "usage": {
            "primary_tool": "repo_quality_intelligence",
            "focus": "portable, reusable quality intelligence from day one",
        },
    }


if __name__ == "__main__":
    mcp.run()
