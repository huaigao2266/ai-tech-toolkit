#!/usr/bin/env python3
"""Deploy muse-phone-relay Worker with Durable Object binding + secrets via Cloudflare API."""
import json, sys, urllib.request, urllib.error, uuid, os
sys.path.insert(0, "/opt/muse/skills/custom-connector-setup/bin")
from dynamic_credentials import add_surrogate_to_request, read_json_response

ACCOUNT = os.environ.get("CLOUDFLARE_ACCOUNT_ID", "")  # set locally, never commit
SCRIPT = "muse-phone-relay"
BASE = f"https://api.cloudflare.com/client/v4/accounts/{ACCOUNT}/workers/scripts/{SCRIPT}"
RELAY_DIR = os.path.expanduser("~/workspace/android-control/relay")

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        raise RuntimeError("redirect refused")

def call(method, url, data=None, ctype=None):
    req = urllib.request.Request(url, data=data, method=method)
    if ctype:
        req.add_header("Content-Type", ctype)
    add_surrogate_to_request(req, "custom.cloudflare", allowed_hosts=["api.cloudflare.com"])
    try:
        with urllib.request.build_opener(NoRedirect()).open(req, timeout=60) as r:
            return r.status, read_json_response(r)
    except urllib.error.HTTPError as e:
        body = e.read().decode("utf-8", "replace")
        try:
            return e.code, json.loads(body)
        except Exception:
            return e.code, {"raw": body[:500]}

# 1. verify token
status, resp = call("GET", "https://api.cloudflare.com/client/v4/user/tokens/verify")
print("token verify:", status, resp.get("success"), (resp.get("result") or {}).get("status"))
if not resp.get("success"):
    print(json.dumps(resp)[:800]); sys.exit(1)

# 2. upload worker with DO binding + migration
code = open(os.path.join(RELAY_DIR, "worker.js"), "rb").read()
metadata = {
    "main_module": "worker.js",
    "compatibility_date": "2026-12-01",
    "bindings": [{"type": "durable_object_namespace", "name": "RELAY", "class_name": "Relay"}],
    "migrations": {"new_tag": "v1", "new_sqlite_classes": ["Relay"]},
}
boundary = "----muse" + uuid.uuid4().hex
parts = []
parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"metadata\"\r\nContent-Type: application/json\r\n\r\n".encode()
             + json.dumps(metadata).encode() + b"\r\n")
parts.append(f"--{boundary}\r\nContent-Disposition: form-data; name=\"worker.js\"; filename=\"worker.js\"\r\nContent-Type: application/javascript+module\r\n\r\n".encode()
             + code + b"\r\n")
parts.append(f"--{boundary}--\r\n".encode())
status, resp = call("PUT", BASE, b"".join(parts), f"multipart/form-data; boundary={boundary}")
print("upload:", status, resp.get("success"))
if not resp.get("success"):
    print(json.dumps(resp)[:1200]); sys.exit(1)

# 3. set secrets from tokens.env
tokens = {}
for line in open(os.path.join(RELAY_DIR, "tokens.env")):
    if "=" in line:
        k, v = line.strip().split("=", 1)
        tokens[k] = v
for name in ("PHONE_TOKEN", "ADMIN_TOKEN"):
    payload = json.dumps({"name": name, "text": tokens[name], "type": "secret_text"}).encode()
    status, resp = call("PUT", BASE + "/secrets", payload, "application/json")
    print("secret", name, ":", status, resp.get("success"))
    if not resp.get("success"):
        print(json.dumps(resp)[:800]); sys.exit(1)

print("DEPLOY_OK")
