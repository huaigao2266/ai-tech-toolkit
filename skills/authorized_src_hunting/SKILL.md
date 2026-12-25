# Authorized SRC Hunting

## Check eligibility and scope before targets

- Read the account gates in order before you recommend any project. Cover real name verification, compliance exams, first valid vulnerability rules, severity thresholds, confidentiality agreements, enrollment and whether the submission entry is unlocked.

- Treat a public reward range as advertising, not eligibility. A cash project the account cannot yet enter is a later target, and the first job is whatever unlocks it.

- Leave identity steps to the user. The user registers, verifies identity, signs agreements, submits and receives payment in their own name.

- Prepare the user for a compliance exam before any timer starts. Teach the platform rules first and let the user answer the exam questions themselves.

- Copy the authorized asset scope exactly as the platform states it. Treat an undefined scope word such as unlimited as undefined, never as permission to test product domains, console subdomains, apps or APIs.

- Ask the platform to define an ambiguous scope early, in parallel with screening clearly in scope assets. Show the user the exact wording before anything is sent in their name, and test only the explicitly listed assets until the answer arrives.

- Keep gated project details inside the platform. Do not ask the user to screenshot asset lists, reward tables or vulnerability details that sit behind enrollment or a confidentiality agreement, and work from redacted descriptions instead.

## Screen for a testable surface first

- Check the prefilled or listed domain itself before you check the vendor. Look for self registration, login, search, upload, comments or a user center on that exact domain.

- Rank vendor confirmation activity second. A vendor that confirms many reports still gives no first vulnerability when the listed domain is a static marketing site and the product lives on an unlisted subdomain.

- Screen a batch of candidates for surface before you deep check any one of them. Record a one line reason for each skip so the same static sites are not checked again next session.

- Change the screening rule after two or three candidates fail the same way. Escalate the scope question or switch to vendors whose listed domain is itself the product instead of checking more sites of the same kind.

- Stop at unclear ownership. A redirect to a third party sign on page or an asset you cannot attribute to the vendor is out of scope until the platform says otherwise.

- Aim at the severity that counts. When low severity does not unlock the next gate, do not spend a submission slot or reputation on configuration trivia or on public profile fields echoed back by a confirmation page.

## Validate minimally with the user's own accounts

- Use accounts the user registered themselves, two of them when the question is whether one user can reach another user's data. Put a unique marker in the test account so any echo can be attributed to it.

- Read the visible field limits on the user's screenshot before you suggest a marker, nickname or test value. A value the form rejects costs a round trip and breaks the flow.

- Stop at the smallest proof that settles the question. Do not scan, brute force, traverse other users' identifiers, touch real user data, change amounts or complete a payment to make a finding look bigger.

- Confirm the page in front of the user is the page your instruction assumes before you tell them to fill it. A feedback form and a submission form can look alike, and filling the wrong one wastes the step.

- Have the user reproduce the finding by hand before you draft the report. Platforms penalize unverified machine generated reports, and the user's own reproduction is the evidence the report stands on.

- Draft the report from what was actually observed. State the asset, the scope line that covers it, the steps, the observed result and the severity reasoning, and show the user the full text for confirmation before submission.

## Report progress and stop cleanly

- Separate what was checked, what was found too weak to submit, and what is blocked on a scope answer.

- Never promise income or a first valid vulnerability by a date. Say what the next gate needs and what would have to be true for the next target to work.

- Stop operating the user's browser the moment they say to end work. Record the resume point, including pending platform replies, candidates already ruled out and the conditional next targets for each possible scope answer.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Websites

- [Butian](https://www.butian.net) for public project screening and platform rules. Carry the eligibility gates and the exact scope wording into `browser.browse`, and verify reward, enrollment and asset details on the live page rather than from search results.

## Alternatives for better results

- Practice the vulnerability class in a free legal lab before testing a live vendor when the user has never reproduced that class by hand.

- Ask platform support the scope question by phone during working hours when a written feedback form would leave the hunt blocked for days.
