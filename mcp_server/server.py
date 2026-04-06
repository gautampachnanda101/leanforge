from __future__ import annotations

import os
import re
import shlex
import shutil
import subprocess
import json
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


def _parse_rg_lines(stdout: str, max_lines: int = 500) -> list[dict[str, object]]:
    rows: list[dict[str, object]] = []
    for raw in stdout.splitlines()[: max(1, min(max_lines, 2000))]:
        parts = raw.split(":", 2)
        if len(parts) != 3:
            continue
        file_path, line_no, text = parts
        try:
            line_int = int(line_no)
        except ValueError:
            continue
        rows.append({"file": file_path, "line": line_int, "text": text.strip()})
    return rows


def _group_by_file(rows: list[dict[str, object]], max_files: int = 30) -> list[dict[str, object]]:
    grouped: dict[str, list[dict[str, object]]] = {}
    for row in rows:
        path = str(row["file"])
        grouped.setdefault(path, []).append(row)

    ranked = sorted(grouped.items(), key=lambda kv: len(kv[1]), reverse=True)[: max(1, min(max_files, 200))]
    return [
        {
            "file": path,
            "matches": len(items),
            "snippets": [{"line": int(i["line"]), "text": str(i["text"])} for i in items[:5]],
        }
        for path, items in ranked
    ]


def _symbol_search_patterns(symbol: str) -> dict[str, str]:
    escaped = re.escape(symbol)
    return {
        "definition": (
            rf"(^\s*(def|class)\s+{escaped}\b)|"
            rf"(^\s*func\s+{escaped}\b)|"
            rf"(^\s*(type|interface|struct|enum)\s+{escaped}\b)|"
            rf"(^\s*(const|var|let)\s+{escaped}\b)|"
            rf"(^\s*{escaped}\s*[:=].*)"
        ),
        "reference": rf"\b{escaped}\b",
    }


def _command_exists(name: str) -> bool:
    return shutil.which(name) is not None


def _collect_renovate_scan(repo: Path) -> dict[str, object]:
    config_candidates = [
        "renovate.json",
        "renovate.json5",
        ".renovaterc",
        ".renovaterc.json",
        ".github/renovate.json",
    ]
    config_paths = [p for p in config_candidates if (repo / p).exists()]

    ecosystem_files: list[tuple[str, list[str]]] = [
        ("npm", ["package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock"]),
        ("python", ["pyproject.toml", "requirements.txt", "poetry.lock", "Pipfile"]),
        ("go", ["go.mod", "go.sum"]),
        ("docker", ["Dockerfile", "docker-compose.yml", "docker-compose.yaml"]),
        ("github-actions", [".github/workflows"]),
        ("terraform", ["main.tf", "versions.tf"]),
    ]
    ecosystems: list[str] = []
    for ecosystem, paths in ecosystem_files:
        if any((repo / p).exists() for p in paths):
            ecosystems.append(ecosystem)

    content = ""
    for p in config_paths:
        try:
            content += (repo / p).read_text(encoding="utf-8").lower() + "\n"
        except Exception:
            continue

    checks: list[dict[str, object]] = [
        {"id": "config_present", "passed": len(config_paths) > 0, "weight": 30, "hint": "Add renovate.json with baseline rules."},
        {"id": "schedule_defined", "passed": "schedule" in content, "weight": 10, "hint": "Define update schedule windows."},
        {"id": "grouping_rules", "passed": "packagerules" in content or "groupname" in content, "weight": 15, "hint": "Group related updates to reduce PR noise."},
        {"id": "automerge_strategy", "passed": "automerge" in content, "weight": 10, "hint": "Configure guarded automerge for safe updates."},
        {"id": "lockfile_maintenance", "passed": "lockfilemaintenance" in content, "weight": 10, "hint": "Enable lockfile maintenance for dependency health."},
        {"id": "dashboard_enabled", "passed": "dependencydashboard" in content, "weight": 10, "hint": "Enable dependency dashboard for triage."},
        {"id": "security_labeling", "passed": "labels" in content or "vulnerability" in content, "weight": 5, "hint": "Add labels/priority hints for security updates."},
        {"id": "multi_ecosystem", "passed": len(ecosystems) >= 2, "weight": 10, "hint": "Ensure Renovate covers all detected ecosystems."},
    ]

    max_points = sum(int(item["weight"]) for item in checks)
    earned = sum(int(item["weight"]) for item in checks if bool(item["passed"]))
    score = int(round((earned / max_points) * 100)) if max_points else 0
    recommendations = [{"id": str(item["id"]), "action": str(item["hint"])} for item in checks if not bool(item["passed"])]

    baseline_config = {
        "$schema": "https://docs.renovatebot.com/renovate-schema.json",
        "extends": ["config:recommended"],
        "dependencyDashboard": True,
        "lockFileMaintenance": {"enabled": True},
        "separateMajorMinor": True,
        "prConcurrentLimit": 8,
        "packageRules": [
            {
                "matchUpdateTypes": ["patch", "minor"],
                "automerge": True,
                "groupName": "safe updates",
            }
        ],
        "timezone": "UTC",
        "schedule": ["before 5am on monday"],
        "labels": ["dependencies", "renovate"],
    }

    return {
        "repo_path": str(repo),
        "config_present": len(config_paths) > 0,
        "config_paths": config_paths,
        "ecosystems": ecosystems,
        "score": score,
        "findings": checks,
        "recommendations": recommendations,
        "baseline_config": baseline_config,
    }


def _sanitize_backstage_name(value: str) -> str:
    v = value.strip().lower().replace("_", "-").replace(" ", "-")
    v = re.sub(r"[^a-z0-9-]", "", v)
    v = v.strip("-")
    return v or "component"


def _normalize_github_slug(remote: str) -> str:
    value = remote.strip().removesuffix(".git")
    for prefix in ("https://github.com/", "http://github.com/", "git@github.com:"):
        if value.startswith(prefix):
            return value[len(prefix):]
    return value


def _collect_backstage_catalog(
    repo: Path,
    name: str,
    owner: str,
    system: str,
    component_type: str,
    lifecycle: str,
    description: str,
) -> dict[str, object]:
    remote = _run_cmd(["git", "remote", "get-url", "origin"], repo_path=str(repo), timeout_seconds=10, require_git=True)
    remote_url = str(remote.get("stdout", "")).strip() if bool(remote.get("ok", False)) else ""

    languages = _detect_languages(repo, max_languages=5)
    tags = ["leanforge", "developer-tooling"]
    tags.extend(_sanitize_backstage_name(str(item.get("language", ""))) for item in languages)
    tags = [t for i, t in enumerate(tags) if t and t not in tags[:i]]

    lines = [
        "apiVersion: backstage.io/v1alpha1",
        "kind: Component",
        "metadata:",
        f"  name: {_sanitize_backstage_name(name)}",
        f"  description: {json.dumps(description)}",
        "  annotations:",
    ]
    if remote_url:
        lines.append(f"    github.com/project-slug: {_normalize_github_slug(remote_url)}")
    lines.extend([
        "  tags:",
        *[f"    - {tag}" for tag in tags],
        "spec:",
        f"  type: {_sanitize_backstage_name(component_type)}",
        f"  lifecycle: {_sanitize_backstage_name(lifecycle)}",
        f"  owner: {owner}",
        f"  system: {_sanitize_backstage_name(system)}",
    ])
    catalog_yaml = "\n".join(lines) + "\n"

    return {
        "repo_path": str(repo),
        "name": _sanitize_backstage_name(name),
        "owner": owner,
        "system": _sanitize_backstage_name(system),
        "type": _sanitize_backstage_name(component_type),
        "lifecycle": _sanitize_backstage_name(lifecycle),
        "repo_url": remote_url,
        "catalog_yaml": catalog_yaml,
        "hints": [
            "Save output as catalog-info.yaml in repository root.",
            "Register catalog-info.yaml in Backstage catalog locations.",
            "Add API/System entities as your architecture map grows.",
        ],
    }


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
def renovate_scanner(repo_path: str | None = None) -> dict[str, object]:
    """Scan Renovate readiness, detected ecosystems, and baseline config guidance."""
    repo = _resolve_repo(repo_path)
    return _collect_renovate_scan(repo)


@mcp.tool()
def backstage_catalog_generator(
    repo_path: str | None = None,
    name: str | None = None,
    owner: str = "group:default/platform",
    system: str = "developer-tooling",
    component_type: str = "service",
    lifecycle: str = "production",
    description: str = "LeanForge component",
) -> dict[str, object]:
    """Generate Backstage catalog-info.yaml content from repository metadata."""
    repo = _resolve_repo(repo_path)
    safe_name = name.strip() if isinstance(name, str) and name.strip() else repo.name
    return _collect_backstage_catalog(
        repo=repo,
        name=safe_name,
        owner=owner,
        system=system,
        component_type=component_type,
        lifecycle=lifecycle,
        description=description,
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


@mcp.tool()
def connector_capability_catalog() -> dict[str, object]:
    """Return a connector-first catalog for AI assistants and CLI orchestrators."""
    return {
        "name": "leanforge",
        "mode": "connector-first",
        "intent": "single capability layer for AI coding assistants and terminal workflows",
        "surfaces": {
            "cli": [
                "leanforge status",
                "leanforge setup",
                "leanforge ask",
                "leanforge quality",
                "leanforge stack",
                "leanforge renovate-scan",
                "leanforge backstage-catalog",
                "leanforge quality-model",
                "leanforge quickstart",
                "leanforge search",
                "leanforge git-status",
                "leanforge git-commits",
                "leanforge git-show",
                "leanforge git-history",
                "leanforge git-blame",
            ],
            "mcp_tools": [
                "machine_setup_help",
                "machine_setup_status",
                "run_machine_setup",
                "git_status",
                "git_recent_commits",
                "git_show_commit",
                "git_file_history",
                "git_blame",
                "repo_fast_search",
                "code_intelligence_query",
                "code_intelligence_find_symbol",
                "code_intelligence_impact",
                "repo_quality_intelligence",
                "engineering_stack_intelligence",
                "renovate_scanner",
                "backstage_catalog_generator",
                "quality_model_catalog",
                "connector_capability_catalog",
                "assistant_connection_guide",
            ],
        },
        "workflow_contract": {
            "execution_order": [
                "machine_setup_status",
                "git_status",
                "git_recent_commits",
                "repo_fast_search",
                "repo_quality_intelligence",
                "engineering_stack_intelligence",
            ],
            "safety": [
                "bounded output",
                "non-destructive defaults",
                "explicit opt-in for setup changes",
            ],
            "output_style": "json-first for assistant interoperability",
        },
    }


@mcp.tool()
def assistant_connection_guide() -> dict[str, object]:
    """Return integration playbook for common AI coding assistants and CLI tools."""
    shared_prompt = (
        "Use LeanForge as the connector layer. Start with machine_setup_status, then git_status, "
        "git_recent_commits, repo_fast_search, and only then quality/stack analysis. "
        "Run run_machine_setup only if the user explicitly requests environment changes."
    )
    return {
        "positioning": "LeanForge provides one stable capability contract across assistants and terminal tooling.",
        "assistants": [
            {
                "name": "GitHub Copilot Chat",
                "integration": "MCP server",
                "recommended_server": "leanforge-global",
                "starter_prompt": shared_prompt,
            },
            {
                "name": "Cursor",
                "integration": "MCP server",
                "recommended_server": "leanforge",
                "starter_prompt": shared_prompt,
            },
            {
                "name": "Claude Code",
                "integration": "MCP-compatible tool bridge",
                "recommended_server": "leanforge",
                "starter_prompt": shared_prompt,
            },
            {
                "name": "Aider",
                "integration": "CLI orchestration",
                "recommended_server": "leanforge CLI + JSON output",
                "starter_prompt": "Use leanforge quickstart --json then run quality and stack checks before patching code.",
            },
            {
                "name": "Terminal-first workflows",
                "integration": "direct CLI",
                "recommended_server": "leanforge binary",
                "starter_prompt": "Run leanforge quickstart, then leanforge ask for intent routing.",
            },
        ],
        "portable_cli_sequence": [
            "leanforge quickstart --json",
            "leanforge status",
            "leanforge git-status",
            "leanforge git-commits --limit 10",
            "leanforge quality",
            "leanforge stack",
        ],
    }


@mcp.tool()
def code_intelligence_find_symbol(
    symbol: str,
    repo_path: str | None = None,
    max_results: int = 120,
) -> dict[str, object]:
    """Find likely symbol definitions and references across a repository (Sourcegraph-style quick navigation)."""
    repo = _resolve_repo(repo_path)
    safe_limit = max(10, min(max_results, 500))
    patterns = _symbol_search_patterns(symbol)

    def_res = _run_cmd(
        ["rg", "-n", "--no-heading", "--smart-case", "--max-count", str(safe_limit), "-e", patterns["definition"]],
        repo_path=str(repo),
        timeout_seconds=20,
        max_output_chars=80000,
    )
    ref_res = _run_cmd(
        ["rg", "-n", "--no-heading", "--smart-case", "--max-count", str(safe_limit), "-e", patterns["reference"]],
        repo_path=str(repo),
        timeout_seconds=20,
        max_output_chars=80000,
    )

    def_rows = _parse_rg_lines(str(def_res.get("stdout", "")), max_lines=safe_limit)
    ref_rows = _parse_rg_lines(str(ref_res.get("stdout", "")), max_lines=safe_limit)

    return {
        "ok": bool(def_res.get("ok", True)) or bool(ref_res.get("ok", True)),
        "repo_path": str(repo),
        "symbol": symbol,
        "summary": {
            "definitions": len(def_rows),
            "references": len(ref_rows),
            "files_with_hits": len({str(r["file"]) for r in [*def_rows, *ref_rows]}),
        },
        "definitions": _group_by_file(def_rows, max_files=20),
        "references": _group_by_file(ref_rows, max_files=30),
    }


@mcp.tool()
def code_intelligence_impact(
    symbol: str,
    repo_path: str | None = None,
    max_results: int = 200,
) -> dict[str, object]:
    """Estimate impact radius for a symbol by scanning references and listing top affected files."""
    base = code_intelligence_find_symbol(symbol=symbol, repo_path=repo_path, max_results=max_results)
    ref_groups = list(base.get("references", []))
    impacted_files = [g for g in ref_groups if isinstance(g, dict)]
    top_files = impacted_files[:10]

    risk = "low"
    total_refs = int(base.get("summary", {}).get("references", 0)) if isinstance(base.get("summary"), dict) else 0
    if total_refs >= 100:
        risk = "high"
    elif total_refs >= 30:
        risk = "medium"

    return {
        "ok": bool(base.get("ok", False)),
        "repo_path": base.get("repo_path"),
        "symbol": symbol,
        "impact": {
            "risk": risk,
            "total_references": total_refs,
            "affected_files": len(impacted_files),
            "top_files": top_files,
        },
        "guidance": [
            "Review top_files first and identify tests covering these codepaths.",
            "If risk is medium/high, prefer incremental refactors with validation after each step.",
            "Use git_recent_commits scoped by affected file to identify likely owners.",
        ],
    }


@mcp.tool()
def code_intelligence_query(
    query: str,
    repo_path: str | None = None,
    include_glob: str | None = None,
    max_results: int = 150,
) -> dict[str, object]:
    """Structured cross-file query with grouped snippets (Sourcegraph-style code search result view)."""
    repo = _resolve_repo(repo_path)
    safe_limit = max(10, min(max_results, 800))
    cmd = ["rg", "-n", "--no-heading", "--smart-case", "--max-count", str(safe_limit), query]
    if include_glob:
        cmd.extend(["-g", include_glob])

    result = _run_cmd(
        cmd,
        repo_path=str(repo),
        timeout_seconds=20,
        max_output_chars=120000,
    )
    rows = _parse_rg_lines(str(result.get("stdout", "")), max_lines=safe_limit)
    grouped = _group_by_file(rows, max_files=40)

    return {
        "ok": bool(result.get("ok", False)),
        "repo_path": str(repo),
        "query": query,
        "total_matches": len(rows),
        "files_with_matches": len(grouped),
        "results": grouped,
    }


if __name__ == "__main__":
    mcp.run()
