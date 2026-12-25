# Existing Program Revision

## Freeze the change list before building

- Separate your review from the user's instructions. A list of problems you found is advice, not a change list, until the user adopts specific items from it.

- Wait for the named changes when the user says to keep the old interface or change only what they propose. Do not build a version from your own suggestions in the meantime, even when the build is quick.

- Restate the exact changes back in a short list before you build when any item could be read two ways. Keep everything outside that list as it was, including layout, labels, defaults, refresh behavior and state wording.

- Say plainly when the user supplied only a compiled program with no source. A rewrite can match the visible behavior, but protocol details and state rules you cannot see are unknowns to confirm, not details to invent.

- Ask which behavior wins when two requests pull against each other, such as a roomier layout and compact modules for a personal debug tool. A screenshot of a proposed layout settles size questions faster than another executable.

## Keep the old interface faithful

- Compare the new screen against a screenshot of the old one at the same window size. Check module proportions, spacing and empty areas with your own eyes, not only the markup.

- Wire every visible control or remove it. A navigation item, button or checkbox that looks clickable and does nothing reads as a broken program, however correct the rest is.

- Preserve the old defaults unless the user named a change. Polling and auto refresh start only when the user turns them on when that is how the old program behaved, and the not yet reading state stays blank or neutral rather than alarming.

- Keep confirmed state, inferred state and no data state visibly distinct. Apply any timeout or return to initial state exactly as specified, and test that timer instead of trusting the code that sets it.

## Self-test the delivered build

- Run the exact file you will deliver, not only the source or a development server. A page and an interface endpoint returning success is not a self-test.

- Test the first run the user will actually have. Cover a fresh start, the previous version still running, a busy port or second instance, closing and reopening, and the target device or service being unreachable.

- Make startup failure stay visible with its reason. A window that flashes and exits hides the one fact the user needs, so fall back to another port or hold the error on screen.

- Click through every control in the final build, including navigation, toggles on and off, and the cancel path of any confirmation. Screenshot the result and inspect proportions, overlap and blank space before delivery.

- Simulate the device or service responses when you can, including no signal and stale data. Name what remains untested on real hardware instead of implying the field test already happened.

- List the exact changes and the tests you actually ran in the delivery note. Do not claim a build was self-tested when only its page loaded.

## Stop cleanly when the user rejects a version

- Stop building new versions the moment the user says stop or calls the work careless. Acknowledge the specific misses they named and leave the old program as the working one.

- Resume only when the user asks again and names the changes. Start that round from their list and the old interface, not from the rejected version.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Turn the user's field screenshots and logs into test fixtures for the rewrite. Replaying the exact states they captured catches behavior drift that invented test data misses.

- Keep the old and new versions runnable side by side with distinct names and ports while the user compares them. The old tool stays available if the new one disappoints.
