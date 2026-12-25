# Gemini

- `custom.gemini` connects Muse to Google Gemini through its REST API. It authenticates with the registered `api_key` credential in the `x-goog-api-key` header and calls only `generativelanguage.googleapis.com`.

- The helper `~/workspace/custom-connectors/custom.gemini/bin/ask.py` sends one prompt and prints the text reply. It defaults to model `gemini-flash-latest` and accepts a model name as the second argument.

## Ask Gemini

- Run the helper with the prompt as the first argument.

```bash
python3 ~/workspace/custom-connectors/custom.gemini/bin/ask.py "<prompt>"
```

- Pass a model name as the second argument to use another model, for example `gemini-pro-latest` for harder questions.

- Verified 2026-12-20 with a self-introduction prompt. The model `gemini-2.5-flash` returned 404 on this free-tier key, while `gemini-flash-latest` worked.

## Recovery

- On a 401 or 403, confirm the request carried the credential, then ask the user to re-enter the key through a reconnect link.

- On a 404 for a model, list models at `GET /v1beta/models` and pick a current `generateContent` model.
