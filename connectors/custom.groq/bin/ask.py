import json,sys,urllib.request
sys.path.insert(0,"/opt/muse/skills/custom-connector-setup/bin")
from dynamic_credentials import add_surrogate_to_request, read_json_response
class NoRedirect(urllib.request.HTTPRedirectHandler):
    def redirect_request(self,*a): raise RuntimeError("redirect refused")
prompt=sys.argv[1] if len(sys.argv)>1 else "hi"
model=sys.argv[2] if len(sys.argv)>2 else "openai/gpt-oss-120b"
body=json.dumps({"model":model,"messages":[{"role":"user","content":prompt}]}).encode()
req=urllib.request.Request("https://api.groq.com/openai/v1/chat/completions",data=body,headers={"Content-Type":"application/json","User-Agent":"Mozilla/5.0"})
add_surrogate_to_request(req,"custom.groq",allowed_hosts=["api.groq.com"])
try:
    with urllib.request.build_opener(NoRedirect()).open(req,timeout=60) as r:
        d=read_json_response(r)
    print(d["choices"][0]["message"]["content"])
except urllib.error.HTTPError as e:
    print("HTTP",e.code,e.read().decode()[:500]);sys.exit(1)
