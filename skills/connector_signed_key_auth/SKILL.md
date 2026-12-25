# Connector Signed Key Auth

This amendment corrects [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md) for providers whose key is not sent raw. The base skill supplies everything else.

## Check the signing rule before asking for the key

- Read the official authentication example for the exact API version and endpoint you will call before you call `credentials.request_api_access`. A provider can accept a raw key on one version and require a signed token on another, so a general product page does not settle it.

- Treat a key shown as two dot joined parts, an id and a secret, as a warning sign rather than proof. Check whether the docs build a JWT or another signed token from those parts and send that token in the Authorization header instead of the key itself.

- Stop before registration when the only documented route needs request signing and Muse cannot sign with the stored credential. Tell the user plainly that this provider cannot be connected that way yet, so they do not copy and re-enter a key that was never going to work.

- Prefer a documented raw key endpoint or an official MCP server when the provider offers one beside the signed route. Verify that endpoint with a harmless read before you describe the connection as working.

## Diagnose a 401 in the right order

- Recheck the authentication docs for signing, token expiry and required claims after a 401, once you have confirmed the request carried the credential to a registered host with the registered placement. Do this before you ask the user to copy the key again or reconnect.

- Attribute a 401 to an incomplete copy only with evidence, such as a masked value on the page the user copied from. An unexplained 401 is not that evidence.

- Stop asking for another copy after a second identical rejection. A repeated 401 after a careful re-entry points at the scheme, the endpoint or the account, and another round only costs the user effort.

- Correct an earlier wrong attribution in plain words when the docs show a signing requirement. Say that copying again, on any device, will not change the result, and name what would have to change for the connection to work.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Use a different provider with a raw key or OAuth route when the signed provider is one of several ways to get the same capability. Say what the swap loses, if anything, before you switch.

- Use the provider website through `browser.browse` for a one-off task when its API cannot be connected. Keep credentials and verification steps with the user.
