# Model domains and strategic roles

Define a domain around work people recognize. Classify its strategic role in the system that cares about it. The same domain can have a different role elsewhere.

## Make the investment decision explicit

The [Personal task list strategy](../../../examples/todo/specs/personal-task-list.system.spec.md#domain-strategy) makes three choices.

| Domain | Role | Why it matters here |
| --- | --- | --- |
| Daily planning | Core | Suggesting what deserves attention helps people decide what fits today. |
| Task lists | Supporting | The planner needs to retain each task, its list and its progress. |
| Calendaring | Generic | An existing calendar already manages appointments. |

For a scheduling product, calendaring might be the main reason customers choose it. “Generic” says nothing about the reliability users need.

## Connect the work to the architecture

Put the domain’s meaning and any local vocabulary in a [domain specification](../specifications/domains.md). Under **Domain strategy** in the system, link to that domain and explain the role. Under **Domain responsibilities** in a system or component, link the work it performs to the relevant domain.

The [Daily planner](../../../examples/todo/app/internal/planning/specs/daily-planner.component.spec.md) decides why to suggest a task. Ask which decision a component owns before assigning it a domain. Calling the calendar reader alone doesn’t make the planner responsible for calendaring.
