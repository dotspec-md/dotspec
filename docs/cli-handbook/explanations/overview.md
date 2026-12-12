# What is dotspec?

dotspec is a way to write software requirements in Markdown and a command-line tool for checking and publishing them. Keep the sources in your repository. Run `dotspec build` to produce a linked specification that anyone can read in a Markdown viewer.

## Start with a decision

A hotel wants to prevent double bookings. If a second guest requests the same room for the same night, the desk must decline the request **and keep the original reservation**. A developer can replace the reservation system and still use those two outcomes to judge the new one.

[Read the booking requirement](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md). The statement describes the behavior. The conditions say which request arrived first. The criterion tells a reviewer what to check in the reservation list.

## Find the right part of a specification

In the [To-do example](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md), a person remembers mailing a parcel but forgets which list they used. Four questions lead to different parts of the specification.

- **Context** — Why does the owner need to find old tasks?
- **Functionality** — How can the owner search across lists?
- **Requirements** — Should a completed task still appear in the results?
- **Design** — How do tasks keep their identity when two titles match?

[Follow the links between these decisions](how-specifications-fit-together.md) or [choose a specification type](../guides/choose-a-specification-type.md) for a decision of your own.

## Use the specification during a change

| If you need to… | Start here |
| --- | --- |
| Agree on the behavior | [Write a requirement](../guides/write-effective-requirements.md) and try a case where reasonable people might disagree. |
| Implement a feature | [Find the relevant requirement](../guides/find-a-requirement.md) and distinguish the decisions already made from choices still open. |
| Change a rule | [Trace its dependencies](../guides/trace-dependencies.md) before editing the source. |
| Decide whether to accept a change | [Review the evidence](../guides/review-an-implementation.md) for the revision under consideration. |

## What the CLI checks

`dotspec check` inspects the structure of your files, the references it can resolve and, for a whole project with publication enabled, the generated reports. Your team still decides whether the behavior is right. Your own tests and review procedures establish what the implementation does.

[Build your first specification](../guides/build-your-first-specification.md) with the hotel example, or [tour a complete To-do project](../guides/todo-tour.md) without installing anything.
