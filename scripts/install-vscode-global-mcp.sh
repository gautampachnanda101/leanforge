#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
USER_MCP_PATH="${HOME}/Library/Application Support/Code/User/mcp.json"
SERVER_NAME="leanforge-global"

mkdir -p "$(dirname "$USER_MCP_PATH")"

python3 - <<'PY' "$USER_MCP_PATH" "$REPO_ROOT" "$SERVER_NAME"
from __future__ import annotations

import json
import os
import pathlib
import shutil
import sys

mcp_path = pathlib.Path(sys.argv[1])
repo_root = pathlib.Path(sys.argv[2]).resolve()
server_name = sys.argv[3]

existing: dict = {}
if mcp_path.exists():
    raw = mcp_path.read_text(encoding="utf-8").strip()
    if raw:
        existing = json.loads(raw)

if not isinstance(existing, dict):
    raise SystemExit(f"Expected top-level JSON object in {mcp_path}")

servers = existing.get("servers")
if servers is None:
    servers = {}
if not isinstance(servers, dict):
    raise SystemExit("Expected 'servers' to be a JSON object")

uv_path = shutil.which("uv")
if not uv_path:
    candidate = pathlib.Path.home() / ".local/bin/uv"
    if candidate.exists():
        uv_path = str(candidate)
if not uv_path:
    raise SystemExit("Could not find 'uv'. Install uv first, then rerun this script.")

path_entries = [
    str(pathlib.Path.home() / ".local/bin"),
    "/opt/homebrew/bin",
    "/usr/local/bin",
    "/usr/bin",
    "/bin",
]
existing_path = os.environ.get("PATH", "")
if existing_path:
    path_entries.append(existing_path)

servers[server_name] = {
    "command": uv_path,
    "args": ["run", "python", "-m", "mcp_server.server"],
    "cwd": str(repo_root),
    "env": {
        "PATH": ":".join(path_entries),
    },
}
if "forgeframe-global" in servers and server_name != "forgeframe-global":
    del servers["forgeframe-global"]
existing["servers"] = servers

mcp_path.write_text(json.dumps(existing, indent=2) + "\n", encoding="utf-8")

print(f"Updated: {mcp_path}")
print(f"Server: {server_name}")
print(f"Command: {uv_path}")
print(f"CWD: {repo_root}")
PY

echo
echo "Done. Reload VS Code window to pick up MCP changes."
