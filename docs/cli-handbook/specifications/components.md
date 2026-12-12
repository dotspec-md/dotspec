# Components

A part of a system warrants its own specification when it matters **which part is responsible**. A person using To-do wants to see the same tasks on returning to the list. A developer changing the browser needs a more specific answer. When the service reports success, can the browser tell the person it is safe to close the list?

## Worked example

This excerpt from To-do names the system that owns Task application. Read **Responsibilities** to see which part must detect a stale edit, even if the task looks unchanged.

```markdown task-application.component.spec.md wrap
---
type: component-spec
specifications:
  - name: Task form actions and fields
    defines: contracts
    source: ../../web/list.html
---
# Task application

## Description

Coordinates task changes and assembles the views served through the task list forms.

## Part of

[Personal task list](../../../../specs/personal-task-list.system.spec.md).

## Responsibilities

Compare the submitted revision with the saved task before changing it. A previous revision stays stale even if the task has returned to Open. On a mismatch the browser can [review the current task](../../../../specs/requirements/stale-task-state.requirement.spec.md). Completing a task settles its progress, outstanding reply and daily selection in one transaction. [Acknowledge after commit](requirements/acknowledge-after-commit.requirement.spec.md) governs when the browser can report success. [Preserve tasks across restart](../../../../specs/requirements/restart.requirement.spec.md) defines what the owner can recover after a successful response.
```

[View complete source](../../../examples/todo/app/internal/application/specs/task-application.component.spec.md) · [View generated report](../../../examples/todo/specification/components/task-application/task-application.component.spec-report.md)

## Who can confirm a save?

The **Task application** accepts changes from the browser and stores them locally. It is the part that knows whether a change has been committed. If the service replied before committing, the person could see a successful save and still lose it on an immediate restart. This is why the confirmation requirement applies specifically to Task application. Its component page describes the responsibility and points to the Task list forms contract. The requirement states the order that a new implementation must preserve. [Task application](../../../examples/todo/app/internal/application/specs/task-application.component.spec.md#responsibilities) · [Acknowledge after commit](../../../examples/todo/app/internal/application/specs/requirements/acknowledge-after-commit.requirement.spec.md#statement).

Meyer's *Handbook of Requirements and Business Analysis* distinguishes the parts a system contains from the responsibilities assigned to them and the interfaces through which others obtain service. In dotspec a component explicitly names one parent system or component in **Part of**. That makes the architecture readable even when a team moves code between directories. Interacting with another service also gives a team reason to describe the interface between them. Calling that service tells us who participates in the exchange. To call it a component of this system, we still need to know that it belongs inside the system boundary. [Meyer (2022), §§1.8.1–1.8.2 and 3.6, S.1–S.3](https://doi.org/10.1007/978-3-031-06739-6) · [Task application’s declared parent](../../../examples/todo/app/internal/application/specs/task-application.component.spec.md#part-of).

## Specify a component

Use a [subsystem](systems.md) if the part needs its own system boundary. For an independent product, [choose a project boundary](../guides/multiple-projects.md).

Start with a result the caller depends on. For the task application, a successful save means the change has reached storage. Identify the system or component responsible for that result.

1. From the project root, create a directory for the component. With an existing parent at `specs/personal-task-list.system.spec.md` and an empty `app/` directory, run `dotspec -C app new component "Task application" --part-of ../specs/personal-task-list.system.spec.md`. Substitute your component name and paths.
2. Open the file the command prints. Follow **Part of** to confirm the parent. Under **Responsibilities**, describe what the caller relies on. Under **Boundary**, explain where another part takes over.
3. Link any governing interface contract under **Contracts**. Give a commitment that needs its own criterion a requirement in the component’s directory. Run `dotspec check` from the project root and trace that requirement back to the component. [Task application](../../../examples/todo/app/internal/application/specs/task-application.component.spec.md#responsibilities) · [Acknowledge after commit](../../../examples/todo/app/internal/application/specs/requirements/acknowledge-after-commit.requirement.spec.md#statement)

## Describe work in a business domain

Under **Domain responsibilities**, link the words that describe what the component decides, records or delivers to the domain specification. Task lists records which reply is expected and when to follow up. Task application coordinates the save across components. Its interaction links identify the participants. A contribution can cross a subsystem or project boundary. For example, a scheduler that chooses a route using another system’s traffic forecast contributes to routing. It also contributes to forecasting if it revises the forecast from observed delays. Describe the service dependency under **Interacts with**. [Task lists](../../../examples/todo/app/internal/tasklists/specs/task-lists.component.spec.md#domain-responsibilities) · [Assess a business domain](systems.md#assess-a-business-domain)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/<name-slug>.component.spec.md` |
| Required frontmatter | `type: component-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new component` | `Description`, `Part of` |
| Other recognized level-two headings | `Adopts`, `Architecture`, `Authority`, `Boundary`, `Concept uses`, `Contracts`, `Derived from`, `Domain responsibilities`, `Evidence`, `Implementation`, `Interacts with`, `Open questions`, `Out of scope`, `Overview`, `Provided interfaces`, `Purpose`, `Related specifications`, `Relies on`, `Required interfaces`, `Responsibilities`, `Supports`, `Synchronizations` |
| Required for parsing | `Part of` |

Run `dotspec check` for advice about missing content.
