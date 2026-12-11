---
generated_by: dotspec
type: domain-spec-report
source: "../../specs/domains/task-lists.domain.spec.md#task-lists"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Domains](<../domains.md>)

# Task lists

Capturing tasks, filing them where the owner can find them again, and keeping track of which are open, waiting for a reply or complete.

**Systems and components**

- [Task service](<../components/task-service/task-service.component.spec-report.md#domain-responsibilities>) — The service files each task and records its status, including the expected reply and the day to check back while it is waiting.

## Glossary

### Inbox

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../specs/domains/task-lists.domain.spec.md#inbox"} -->

The list that holds a newly captured task until the owner files it elsewhere.

### Expected reply

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../specs/domains/task-lists.domain.spec.md#expected-reply"} -->

The response the owner is waiting for before they can take the next action.

### Follow-up day

<!-- dotspec-doc {"type":"glossary-term-spec-report","documents":"../../specs/domains/task-lists.domain.spec.md#follow-up-day"} -->

The day the owner plans to check for an expected reply. The other person may have promised a different date.

---

[View source](<../../specs/domains/task-lists.domain.spec.md#task-lists>)
