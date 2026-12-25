import json, sys, urllib.request
sys.path.insert(0, "/opt/muse/skills/custom-connector-setup/bin")
from dynamic_credentials import add_surrogate_to_request, read_json_response

class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, *args):
        raise RuntimeError("redirect refused")

prompt = sys.argv[1] if len(sys.argv) > 1 else "用一句话介绍你自己"
model = sys.argv[2] if len(sys.argv) > 2 else "gemini-flash-latest"
url = f"https://generativelanguage.googleapis.com/v1beta/models/{model}:generateContent"
body = json.dumps({"contents": [{"parts": [{"text": prompt}]}]}).encode()
req = urllib.request.Request(url, data=body, headers={"Content-Type": "application/json"})
add_surrogate_to_request(req, "custom.gemini", allowed_hosts=["generativelanguage.googleapis.com"])
with urllib.request.build_opener(NoRedirect()).open(req, timeout=60) as r:
    data = read_json_response(r)
print(data["candidates"][0]["content"]["parts"][0]["text"])
