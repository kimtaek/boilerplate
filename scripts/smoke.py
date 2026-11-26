#!/usr/bin/env python3
"""Use real curl against an explicitly started local acceptance server."""
import base64
import json
import os
from pathlib import Path
import secrets
import subprocess
import sys

root = Path(__file__).resolve().parent.parent
base = sys.argv[1] if len(sys.argv) > 1 else "http://127.0.0.1:18880"
if not base.startswith("http://127.0.0.1:"):
    raise SystemExit("acceptance only allows an explicit loopback HTTP endpoint")
work = root / ".cache" / ("smoke-" + secrets.token_hex(4))
work.mkdir(mode=0o700, parents=True)
token = ""


def request(method, path, body=None, expected=200, authenticated=False):
    output = work / "response.json"
    command = ["curl", "--silent", "--show-error", "--connect-timeout", "3", "--max-time", "15",
               "-X", method, base + path, "-o", str(output), "-w", "%{http_code}"]
    if body is not None:
        command += ["-H", "Content-Type: application/json", "--data-binary", json.dumps(body)]
    if authenticated:
        header = work / "authorization.header"
        header.write_text("Authorization: Bearer " + token + "\n")
        header.chmod(0o600)
        command += ["-H", "@" + str(header)]
    result = subprocess.run(command, capture_output=True, text=True, check=True)
    status = int(result.stdout)
    data = json.loads(output.read_text())
    visible = dict(data)
    if "token" in visible:
        visible["token"] = "<REDACTED>"
    print(f"curl -X {method} {base}{path}" + (" -H 'Authorization: Bearer <REDACTED>'" if authenticated else ""))
    if body is not None:
        print("request: " + json.dumps(body, ensure_ascii=False))
    print(f"HTTP {status}: " + json.dumps(visible, ensure_ascii=False))
    assert status == expected, f"expected {expected}, got {status}"
    return data


request("GET", "/healthz")
request("GET", "/api/v1/rbac/current-permission-context", expected=401)
email = "smoke-" + secrets.token_hex(4) + "@example.test"
request("POST", "/api/v1/auth/register", {"email": email, "password": "local-acceptance-password", "username": "Smoke"})
login = request("POST", "/api/v1/auth/login", {"email": email, "password": "local-acceptance-password"})
token = login["token"]
assert token.count(".") == 2
context = request("GET", "/api/v1/rbac/current-permission-context", authenticated=True)
assert "rbac.context" in context["permissions"]
request("GET", "/api/v1/users", authenticated=True, expected=403)
content = base64.b64encode(b"local SQLite file acceptance\n").decode()
file = request("POST", "/api/v1/files", {"name": "acceptance.txt", "data": content}, authenticated=True)["file"]
assert request("GET", "/api/v1/files/" + file["id"], authenticated=True)["data"] == content
request("DELETE", "/api/v1/files/" + file["id"], authenticated=True)
request("POST", "/api/v1/auth/logout", {}, authenticated=True)
request("GET", "/api/v1/auth/status", authenticated=True, expected=401)
print("SQLite curl acceptance: PASS")
