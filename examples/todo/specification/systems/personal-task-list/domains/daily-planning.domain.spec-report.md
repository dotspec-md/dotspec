---
generated_by: dotspec
type: domain-spec-report
source: "../../../../specs/domains/daily-planning.domain.spec.md#daily-planning"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Domains](<../domains.md>)

# Daily planning

Choosing which unfinished tasks to take on today, given the appointments already on the calendar and the work that might need attention.

**Systems and components**

- [Daily planner](<../components/daily-planner/daily-planner.component.spec-report.md#domain-responsibilities>) — The planner remembers the tasks chosen for each day and gives each suggestion one reason to reconsider it.
- [Personal task list](<../personal-task-list.system.spec-report.md#daily-planning--core>) — The owner chooses which suggestions to add to the day’s plan.

## Glossary

### Day plan

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../../specs/domains/daily-planning.domain.spec.md#day-plan"} -->

The tasks the owner has chosen for one local calendar day. A suggestion becomes part of the plan when the owner chooses it.

### Suggestion

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../../specs/domains/daily-planning.domain.spec.md#suggestion"} -->

An unfinished task with a reason to think about it today, such as a reply to chase. The owner decides whether to take it on.

### Local day

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../../../specs/domains/daily-planning.domain.spec.md#local-day"} -->

The calendar day on the computer serving the list, from midnight until the next midnight. Opening or refreshing a view uses the day at that visit.

---

[View source](<../../../../specs/domains/daily-planning.domain.spec.md#daily-planning>)
