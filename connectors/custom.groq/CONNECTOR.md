# Groq (custom.groq)

Free-tier Groq API, connected 2026-12-20 with user's key (bearer, host api.groq.com).
Helper: `python3 ~/workspace/custom-connectors/custom.groq/bin/ask.py "<prompt>" [model]`
Default model openai/gpt-oss-120b; verified working 2026-12-20. Note: needs a browser-like User-Agent or Cloudflare returns 403/1010.
Free limits approx: 30 RPM, 1000 RPD, 200K tokens/day per model. Other models: openai/gpt-oss-20b, qwen/qwen3.8-27b, whisper-large-v3 (audio).
