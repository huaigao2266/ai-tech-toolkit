# Industrial Material Flow Configuration

## Read the protocol as a flow system

- Read the whole protocol before you count task types. Extract every route, storage zone, material class, trigger point, interface and acceptance test into one working list first.

- Name the hub and the direction of travel. State whether material moves workshop to workshop or always returns to a central store between processes, since that decides which routes should exist.

- Check what each route name actually refers to. A call named after the destination workshop usually moves the previous process material, and reading it the other way invents a missing route and hides the real one.

- Trace branch lines separately from the main chain. A side product that enters the store under its own class needs its own inbound and call types even when it shares an origin with another type, and each workshop that calls it adds a call type.

## Reconcile the document with site reality

- Treat the user's site facts as the authority when they conflict with the protocol. Change the configuration to match the site, and flag the conflicting protocol clause for written client confirmation instead of arguing from the document.

- Follow a manual handling fact through its knock-on effects. Material placed by hand needs no vehicle task, but it still needs a registration entry that records location and quantity and writes back to the upstream system, or later calls have no stock to select and returns have no original record to link to.

- Keep an unresolved route as a marked reserve, not a formal type. State the two site possibilities, what each one adds or removes, and whose written answer decides it.

- Prepare the client confirmation wording with the deliverable. Give each open point as a choice with its configuration consequence, so the answer can be applied to the table without another round of interpretation.

## Check completeness by symmetry

- Build an in, out and return check for every storage zone and material class. A zone with inbound but no call out is a logic gap to raise, even when the protocol route list itself is internally complete.

- Check the linked types a new route drags with it. Enabling a call for stored material usually needs a matching return type for unprocessed remainder, and removing an inbound route can strand the call and return types that depended on its stock.

- Hunt for operations the interfaces mention but no route defines, such as internal transfer or stocktake adjustment. List them as pending confirmation rather than silently adding or dropping a type.

- Separate processed material from unprocessed remainder. Processed output follows the process inbound route, and only unprocessed remainder returns under its original class and identity.

## Decide type, parameter and step

- Make a task type bind the origin zone, destination zone, material class, trigger method, validation rules and accounting node. Two routes that differ in any of those stay separate types even when they share an origin.

- Keep the specific station, storage location, secondary class, vehicle model, and whether the route crosses floors or a door, as task parameters. A type per station or per location explodes the configuration and hides the route logic.

- Keep door, elevator and charging actions as steps inside a task, and keep system synchronisation, retry and cancellation as operations on a task. None of them becomes a task type of its own.

- Group the types under a small set of classes such as inbound, call and return. Report both numbers plainly, the class count and the route type count, so the user can match them to how their dispatch system is structured.

## Pin the accounting and interface nodes

- State the exact event that books stock for each class. Submission and dispatch acceptance are not completion, and inbound, call and return commonly book at different moments such as putaway confirmation and pickup confirmation.

- Record where quantity comes from and what the upstream interface does and does not return. If quantity is entered by hand and the interface writes back location only, say so in the table so nobody configures a quantity sync that cannot exist.

- Record write back timing and ordering per type. A failed write back should not roll back local stock or redispatch a vehicle, and retries for the same unit must keep event order so a later position never overwrites an earlier one.

- List interfaces the protocol depends on but has not yet supplied, with the acceptance tests they block. An undefined location code at pickup or a missing scan lookup interface is a commissioning blocker, not a detail to settle during testing.

## Deliver and self check the configuration

- Deliver a configuration table the user can enter directly, with code, class, origin, destination, material class rule, trigger, location selection rule, quantity source, accounting node, write back timing, blocking validations and notes per type.

- Add a boundaries sheet covering what not to build as a type, what stays a parameter, the reserve types awaiting confirmation and the rules common to all types.

- Self check before delivery. Verify the formal count, unique codes, class subtotals, origin and destination against the route list, and that reserve rows are excluded from the formal count.

- Renumber and resync everything after a deletion or insertion. Update cross references, titles, legends and counts in the same pass, since a stale total is what the client spots first.

- Present the conclusion before the file. Lead with the formal count and any reserve, then the decisions still needed, and attach the table in the same message.

## Available connectors

- Use `muse.connector_search` to find other connectors and `muse.skill_search` to find related skills.

- If nothing here fits, look on the web for a maintained API or MCP server and set it up with [Custom Connectors and MCPs](/opt/muse/skills/custom-connector-setup/SKILL.md), or build a custom connector.

## Alternatives for better results

- Walk one pallet end to end through every process before finalising the types when the route list is hard to read. The walk exposes naming traps and zones that only receive.

- Map each type to its acceptance tests when the user is preparing for commissioning. Types with no test and tests with no type both point at gaps in the protocol.

- Offer a one page flow diagram beside the table when the user has to explain the system to a client or operator team. Keep the diagram routes identical to the table codes.
