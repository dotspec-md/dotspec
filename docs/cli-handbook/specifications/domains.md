# Domains

A domain names work people recognize. In To-do, **Daily planning** covers choosing what to take on today, **Task lists** covers capturing and filing tasks, and **Calendaring** covers the appointments already on the owner’s schedule. The same errand can stay in its list for weeks and be chosen for just one day. The [day plan](../../../examples/todo/specs/domains/daily-planning.domain.spec.md#day-plan) and [Inbox](../../../examples/todo/specs/domains/task-lists.domain.spec.md#inbox) definitions give those decisions distinct names.

## Worked example

In To-do, a suggestion and a day plan mean different things. Read the glossary and decide whether suggesting a task puts it on today’s plan.

```markdown daily-planning.domain.spec.md wrap
---
type: domain-spec
---

# Daily planning

Choosing which unfinished tasks to take on today, given the appointments already on the calendar and the work that might need attention.

## Glossary

### Day plan

The tasks the owner has chosen for one local calendar day. A suggestion becomes part of the plan when the owner chooses it.

### Suggestion

An unfinished task with a reason to think about it today, such as a reply to chase. The owner decides whether to take it on.

### Local day

The calendar day on the computer serving the list, from midnight until the next midnight. Opening or refreshing a view uses the day at that visit.
```

[View complete source](../../../examples/todo/specs/domains/daily-planning.domain.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/domains/daily-planning.domain.spec-report.md)

## Define a domain

Run `dotspec new domain daily-planning`. Name the business activity in the title and explain its scope in the opening paragraph. Add an optional **Glossary** with a level-three heading and definition for each term whose local meaning matters. Other specs can cite the domain or a particular term using an ordinary Markdown link.

A system records its own assessment under **Domain strategy**. Two systems can share a definition and assign it different roles. On a system, subsystem or component, describe the work it actually does under **Domain responsibilities** and link the relevant words to the domain file. Directory placement and parentage do not assign a role. [Assess a business domain](systems.md#assess-a-business-domain) · [Describe a component’s work](components.md#describe-work-in-a-business-domain)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/domains/<slug>.domain.spec.md` |
| Required frontmatter | `type: domain-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new domain` |  |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Glossary`, `Open questions`, `Related specifications`, `Relies on`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
