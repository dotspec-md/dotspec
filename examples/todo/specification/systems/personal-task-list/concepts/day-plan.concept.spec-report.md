---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/day-plan.concept.spec.md#day-plan"
---
[Personal task list](<../personal-task-list.system.spec-report.md>) › [Concepts](<../personal-task-list.system.spec-report.md#concepts>)

# Day plan

## Purpose

Choose the unfinished tasks to take on during one local calendar day.

## Operational principles

At breakfast I choose the books because the library is near the dentist. At lunch the appointment moves. I take the books off my plan and choose the parcel. If I stop before mailing it, the next time I plan a day I can reconsider the parcel.

## State

A task has at most one outstanding selection. Choosing it for the current local day replaces any earlier selection. Today’s plan contains the unfinished tasks selected for today. An earlier outstanding selection can explain a suggestion. Only the owner can turn a suggestion into a selection.

## Actions

[Choose](<#choose>) · [Remove](<#remove>) · [Review a new day](<#review-a-new-day>)

### Choose

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/day-plan.concept.spec.md#choose"} -->

Include an unfinished task in the current day’s plan. Choosing it again on the same day produces one selection.

### Remove

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/day-plan.concept.spec.md#remove"} -->

Withdraw the current day’s choice. The task keeps its home, progress and deadline. Completion or discard clears even an earlier outstanding selection.

### Review a new day

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/day-plan.concept.spec.md#review-a-new-day"} -->

Show the choices for the current local day. Offer each eligible task once under [What needs attention today](<../rules/what-needs-attention-today.rule.spec-report.md>). The owner can also choose unfinished work that has no reason to appear in Suggestions.

## Evidence

Microsoft To Do’s My Day provides the precedent for choosing tasks across lists and reconsidering unfinished work after the day changes. [My Day and suggestions](<https://support.microsoft.com/en-us/todo/my-day-and-suggestions>).

## Related specifications

**Used as**

- [My day plan](<../concept-uses/my-day-plan.concept-use.spec-report.md>)

---

[View source](<../../../../specs/concepts/day-plan.concept.spec.md#day-plan>)
