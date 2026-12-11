# Define system scope and context

Start with an outcome the system can deliver and identify what must already be true around it. “Never miss a meeting” depends on the owner, the calendar and the task list. Which part can the task list actually do?

## Draw the boundary

In the [Personal task list](../../../examples/todo/specs/personal-task-list.system.spec.md), the owner uses appointments to judge what fits today.

- **Inside the system** — read the supplied schedule and display appointments alongside tasks.
- **Outside the system** — maintain appointments and provide the calendar export.
- **At the boundary** — distinguish a valid day with no appointments from a schedule the app can’t read.

Name the people and external systems involved. Record operating conditions under **Environment** and expectations you depend on under **Assumptions**. Give an exchanged file or service its own [interface and contract](specify-interfaces.md) when another team needs to know exactly what to provide.

## Test the boundary

Walk through a failure. If the export is unreadable, who can correct it? What can the owner still do? Put the expected behavior in a requirement. Keep the [system specification](../specifications/systems.md) focused on scope, goals and context.
