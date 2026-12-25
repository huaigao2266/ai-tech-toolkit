# Short Video Production

## Set the target before producing

- Restate the deliverable in concrete terms before generating. Cover duration, aspect ratio, resolution, frame rate, sound, subject and any rule about where assets may come from.

- Say plainly what quality level is reachable when the user names a benchmark such as a studio film. Name the gap and the route you will actually use before the full production, not after delivery.

- Check that the tools the plan needs are installed and working at the start. Start a slow install early and keep storyboarding or audio work moving while it runs, so a missing tool does not silently force a weaker route.

- Benchmark before committing to a render. Time one representative frame or clip, multiply by the total frame or clip count, and choose resolution, frame rate and sample count from that number.

- Tell the user about any compromise the benchmark forces, such as lower resolution, before the long render. Keep duration and frame rate intact when they matter more than resolution, and say which you protected.

## Handle generation limits

- Check any quota, credit balance or rate limit the generation tool exposes before promising a finished video. Count the planned generations, including test clips and likely retakes, against what remains, and say so plainly when the remaining amount cannot cover the plan.

- Phrase the work as an attempt when the remaining quota cannot be checked. Do not announce a specific finished scene as underway until the first generation has actually been accepted.

- Stop when a generation is rejected for quota or rate limits. Do not resubmit the same request or switch routes to get around the limit, and report the limit window exactly as the tool states it rather than inferring it from an error code name or inventing a reset date the tool did not give.

- Record a blocked job as still pending rather than complete, so a later resume continues the original request instead of treating a fallback as delivery.

- Label any interim fallback you offer or deliver for what it is. An image motion version with pan, sway or particles is not the requested character animation, so state which movements it cannot do, such as limbs or facial expression, and keep the original request open.

- Retry a blocked generation automatically only after the user explicitly agrees to that. Offer the retry as a choice, and treat no reply as no agreement rather than permission to schedule it.

## Plan each shot

- Write a shot list where every shot has a start state, a direction of movement and an end state. A subject that waits, then moves forward reads differently from one that backs up first, and generators fill an unspecified start with motion the user did not ask for.

- Specify the subject's equipment and details for the scene, not just the subject. Terrain, weather and activity change what looks right, and a generic subject often arrives with parts that do not fit the setting.

- Fix one reference image or model for a recurring subject and reuse it across every clip. When the user changes the subject's appearance, update the reference first, then regenerate the clips from it so the change stays consistent.

- Honor asset rules exactly as stated. When the user requires everything made from scratch or forbids prefabricated assets, generate models, textures, animation and sound yourself and keep a record of how each was made.

- Produce only the aspect ratio and versions the user asked for. Offer another format in words and wait for a yes, since an unrequested extra version is often unwanted work.

## Check motion and continuity

- Inspect frames from the first seconds of the opening shot, not only mid shot frames. Check the opening at several early timestamps for unwanted reversing, drifting or a start state that contradicts the shot list.

- Check every shot for direction and physical logic. Confirm the subject moves the way the story implies, wheels and limbs match the travel direction, and nothing slides, floats or turns without a cause.

- Build a contact sheet of keyframes across the whole piece and read it before a full render or final stitch. Fix exposure, composition, subject placement and pose problems at keyframe stage, where they are cheap.

- Compare the subject across shots for identity, proportions, colors and the details the user specified. Regenerate a drifting shot from the fixed reference rather than accepting a near match.

## Verify and deliver

- Verify the finished file with `ffprobe` through `muse.exec`. Confirm duration, resolution, frame rate and that audio and video tracks both run the full length.

- Check for black frames and audio problems before delivery. A black frame scan and a loudness or peak level check catch failed renders and clipping that frame inspection misses.

- Deliver the file itself in the same message, with its duration and resolution stated. Describe what changed on a revision in the user's own terms, such as the opening movement or the subject's equipment.

- Keep the project files together, including the cleaned reference image, character or subject sheet, scripts, shot list and finished audio. A revision or a resumed blocked job then regenerates only what changed instead of starting over.

- Report compromises honestly at delivery. State what was reduced and why, and never claim the named benchmark was matched when it was not.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Generate a short test clip or a few keyframes first when the look is uncertain. Confirming style and subject on a small piece avoids regenerating the whole piece.

- Split a long piece into shots and stitch them when one generation cannot hold the duration. Keep the same reference and lighting description in every shot prompt so the seams stay invisible.

- Offer a second route, such as a true 3D pipeline instead of a stylized 2.5D render, when the first result falls short of the user's benchmark. Let the user choose before spending the render time.
