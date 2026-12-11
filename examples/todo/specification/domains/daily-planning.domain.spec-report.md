---
generated_by: dotspec
type: domain-spec-report
source: "../../specs/domains/daily-planning.domain.spec.md#daily-planning"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Domains](<../domains.md>)

# Daily planning

Choosing which unfinished tasks to take on today, given the appointments already on the calendar and the work that might need attention.

**Systems and components**

- [Personal task list](<../personal-task-list.system.spec-report.md#daily-planning--core>) — The owner chooses which suggestions to add to the day’s plan.
- [Task service](<../components/task-service/task-service.component.spec-report.md#domain-responsibilities>) — The service remembers the tasks chosen for each day and suggests unfinished selections and replies due for follow-up.

## Glossary

### Day plan

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../specs/domains/daily-planning.domain.spec.md#day-plan"} -->

The tasks the owner has chosen for one local calendar day. A suggestion becomes part of the plan when the owner chooses it.

---

[View source](<../../specs/domains/daily-planning.domain.spec.md#daily-planning>)
