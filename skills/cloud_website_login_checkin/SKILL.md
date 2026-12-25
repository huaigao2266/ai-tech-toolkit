# Cloud Website Login and Check-in

## Establish the identifier before the first card

- Read the login form label in the cloud browser before you ask for any credential. A field that asks for a username may reject an email address even when that email belongs to the account, and a phone field may want the number without a country code.

- Ask the user in chat for the exact non-secret identifier when the form type is known but the value is not. A username, email address or phone number can be confirmed in chat, and confirming it first prevents a saved login that the site will never accept.

- Explain the secure entry card in the same message that presents it and before the user has to guess what it is. Say that it is not the site login page, name the exact fields to fill, say whether it replaces a saved login, and say that you cannot see the password.

- Refuse a password sent in chat at once and without repeating it. Say that you will not use, store or type it, direct the user to the secure card instead, and advise changing it if it becomes the account password.

- Treat one statement that the user cannot operate the cloud browser as closing that route for this task and later ones. Do not offer takeover again for a login page, a reset page or a verification challenge, and when the user later asks to type into the cloud browser, remind them of that limit and offer the secure card or the user's local browser instead.

## Limit password attempts and reset cycles

- Check the identifier type after the first rejected login before you blame the password. Correcting an email into the username the form actually wants is a different fix from asking the user to re-enter the same password.

- Stop guessing after the second rejected login. Switch to a text or email code login when the site offers one, or move the password reset to the user's local browser, rather than cycling more secure cards and risking an account lock.

- Read the exact password rules and the exact rejection message from the reset page before you present a new password card. State every known rule once, and do not invent extra rules about phone numbers, birthdays or account names unless the page states them.

- End the cloud reset after a second unclear rejection. Give the user the direct site link and short local steps to reset there, then ask them to put that same new password into a secure card so the cloud browser can sign in with it.

- Explain that a local login does not transfer its session to the cloud browser. The local step only proves the account works and establishes a known password, and the cloud sign-in that follows may still trigger a new device code.

## Separate login success from the reward

- Verify the outcome the user actually wants after the cloud login succeeds. Check the balance, grant record or checked-in state on the account page, because a completed login can still leave a daily reward at zero behind a profile or email verification gate.

- Report a gate plainly with the balance you saw and the exact condition the page states. Do not describe the check-in as done from the login alone, and ask before you use a connected mailbox or another account to clear the gate.

- Timebox a slider or similar security challenge on a settings page. Let the browser try, and when it is not passing or the user asks what is happening, switch promptly to the direct local link with step-by-step instructions instead of keeping the user waiting on repeated attempts.

- Check the timestamp and expiry of a verification email before you use its code. An older code from an earlier attempt is not a fresh one, and one resend is enough before you ask the user to check their mailbox.

- Give local steps from the screen the user actually has and include the direct link in the same message. Ask for a screenshot when a label does not match, and confirm the gate is cleared in the cloud account before you report the reward as available.

## Make the recurring check-in honest

- Write the scheduled instructions around the saved cloud login. The run signs in only with that saved login, stops and asks the user when a text code is required, never retries passwords, and never falls back to operating the user's phone unless the user asked for that route.

- Require each run to verify the balance or grant record and to report any profile gate it finds. A run that only opened the site has not confirmed a credit.

- Follow up once when a user step such as email verification is still open, with the link and steps ready. Treat silence as neither completion nor consent, and do not keep re-asking the same question on later runs.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Prefer a code login over a password reset when the site offers both and the password is uncertain. It proves account control in one step and leaves a persistent cloud session for later check-ins.

- Prefer the user's local browser for any step the cloud browser keeps challenging. The user finishing that one step locally and then saving the result through a secure card is faster than repeated cloud attempts.
