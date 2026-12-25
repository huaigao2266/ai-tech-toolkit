# Android Phone Control

## Start from the recorded setup

- Read `~/memory/topics/android-phone-control.md` when it exists before you operate or repair the setup. It holds the pairing, relay, restart and permission details for this phone, and this skill does not replace it.

- Check that the on-phone service is actually online before you promise a phone task. An idle auto-stop, a reboot or a vendor battery freeze can leave the bridge down, and the fix is usually one tap by the user on the phone.

- Confirm the scope of the current task before you touch the phone. Operate only for the work the user just asked for, and treat a new app or a wider permission as a new decision.

- Keep permissions at the level already agreed. Ask before you widen file access, enable any session approval bypass or grant a new sensitive permission, and say what the wider access would let you reach.

## Operate at the speed the bridge allows

- Batch reads and plan taps from the accessibility tree or one screenshot where you can. Remote phone control is slow, and a screenshot after every tap makes it slower.

- Say early when a task will be slow on the phone and offer a faster route when one exists. An API key the user pastes into a secure link, a web page or a PC download often beats driving an app screen by screen.

- Give the user one step at a time when a tap is theirs to make, naming the exact label on their latest screenshot. Confirm they see that screen before you give the next step.

- Change route instead of repeating an instruction the user says had no reaction or is not on their screen. Ask for a screenshot, operate the phone directly when the bridge is up, or switch to the PC or web route, and say which you are doing.

- Stop at payment, verification code and banking surfaces and hand those steps to the user. Never read or copy an API key or password from the phone screen, and warn the user not to screenshot one.

## Stop means verified stopped

- Treat stop, rest, cancel and questions about whether you are still operating as a check first and a reply second. Look for subagents, background commands and browser tasks that hold the phone, and stop or close the ones still able to act.

- Verify that no command to the phone, approval card or queued command is still pending before you tell the user the phone is no longer being touched. A floating overlay can mean only that the service is running, but confirm that before you explain it that way.

- Believe the user's screenshot over your own account when they conflict. Investigate what is still requesting or tapping, stop it, then report what it was.

- Report what remains unfinished when you stop mid task. Say what was already done, what was not, and that resuming waits for the user to ask again.

## Get through setup pitfalls

- Check the visible evidence before you repeat a setup step. A greyed wireless debugging entry with a VPN icon still in the status bar means the VPN is not off yet, whatever the user intended.

- Switch to USB debugging from the user's computer when wireless debugging stays greyed after the VPN is off, the phone is on the same Wi-Fi and USB debugging is enabled. Looping the same toggles wastes the user's patience.

- Write Windows batch scripts in plain ASCII and keep the window open on error. A script with non-ASCII text can fail from encoding alone, and a window that flashes shut hides the error the user needs to photograph.

- Expect vendor install prompts on sideloaded packages and guide the user to the exact approval label on their screen. After a self-update of the control app, expect its service to be stopped and ask the user to restart it.

## Work through long app lists

- Verify which of the apps the user named are actually installed before you promise to work through all of them. A missing app changes the plan, and the user should hear that from a check, not from a failure mid task.

- Record what the first screen shows before you scroll deeper. The bridge can drop during scrolling and leave only viewing and tapping, so candidates already captured are the work that survives the drop.

- Keep the found items and switch to a web route for further screening when scrolling stops working. Verify a web found item is still open inside its app before any action on it, and get the user's confirmation before you apply, send or reply on their behalf.

## Run scheduled phone tasks honestly

- Check the bridge is online and the target app is signed in before a scheduled check-in or similar phone task. When the service is idle-stopped or the app sits on a login or verification page, report that it did not happen and remind the user, instead of attempting credentials.

- Verify the result inside the app, such as a balance or a checked-in state, before you report success. Opening the page is not the check-in, and when the page shows no balance or credit, report the confirmed visit and say the credit itself was not directly verified instead of stating an amount arrived.

- Avoid duplicate manual runs of a daily phone task. One attempt that reaches a login page is enough evidence for that day, and repeated attempts only drain the phone and confuse the record.

- Return the phone to the Muse interface when a check-in finishes, and confirm it is in the foreground before you report done. Leaving the user on the target app page makes the phone feel taken over.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Audit a new phone control tool read-only before you install it. Check the approval card, kill switch and permission use in the code itself, since project pages can claim protections the code does not enforce.

- Try an unproven control tool on a spare device before the user's main phone when one is available. A tool that can tap, type and run shell commands deserves isolation until its behavior is known.
