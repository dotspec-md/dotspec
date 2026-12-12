# Requirements

Suppose a completed task comes back after a restart with the right title and a new identity. Would you accept the result? A requirement states what must happen and under which conditions. In this case the answer depends on whether the task’s identity must survive.

## Worked example

In Booking desk, refusing the second request is only half the promise. Read the **Criterion** and ask whether a desk that cancelled both reservations could pass.

```markdown avoid-double-booking.requirement.spec.md wrap
---
type: requirement-spec
---

# Prevent a second reservation

## Statement

If a room already has a confirmed reservation for a night, the booking desk must decline a second request for that room and night and keep the original reservation.

## Applies to

**Targets:** [Booking desk](../booking-desk.system.spec.md).

### Conditions

The first guest has received confirmation before the second request arrives.

## Criterion

Given a confirmed reservation for Room 12 on 5 June, request Room 12 for the same night as a second guest. The second guest receives a decline. The reservation list for Room 12 on 5 June contains exactly the original reservation.

## Rationale

Both guests need to know whether they have a room before they travel.
```

[View complete source](../../../examples/booking-desk/specs/requirements/avoid-double-booking.requirement.spec.md) · [View generated report](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md)

## How precise should the criterion be?

The To-do application's restart requirement covers changes the service has acknowledged, on the same database and functioning storage. Each surviving entry must retain its identity, title and state, including the expected reply and follow-up date for a waiting entry. Deleted entries must stay absent. Counting missing, unexpected or changed entries gives a **measure**. Requiring zero discrepancies across all three views gives a **criterion** for satisfaction. A new identity violates the requirement even if the screen looks the same. Losing an edit before the service acknowledges it raises a different question, outside this requirement's conditions. [Preserve tasks across restart](../../../examples/todo/specs/requirements/restart.requirement.spec.md).

## Where is the requirement defined?

The more general To-do requirement says where a person can find saved work on returning to the list. The restart requirement *refines* it by spelling out what must survive a process stop. Giving each commitment an address in its governing source lets a use case, a more specific requirement and a test all refer to the same decision. Someone changing the restart test can find out why comparing titles alone would miss a failure. [Resume a partly finished list](../../../examples/todo/specs/requirements/resume-list.requirement.spec.md) · [The restart criterion](../../../examples/todo/specs/requirements/restart.requirement.spec.md#criterion).

ISO/IEC/IEEE 29148 distinguishes the qualities of an individual requirement, including singularity and verifiability, from the completeness and consistency of a set. A requirement written in Markdown has a requirement file. A native specification can give a whole suite one address and individual cases their own fragments. A qualitative statement can already say what would violate it. For instance, a deleted task appearing in any view violates the general requirement. A separate numeric target adds value when the decision depends on a measured bound. [ISO/IEC/IEEE 29148:2018, §§5.2.4–5.2.6](https://www.iso.org/standard/72089.html).

## Can individually assessable requirements conflict?

Two readers could agree on how to verify each requirement and still disagree about what the owner should see. Imagine an exact copy of Thursday’s list restored on Friday. That would preserve the words on the screen, including yesterday’s follow-up cue. The owner needs the saved follow-up day and a cue appropriate to the day of return. Reading the restart and follow-up requirements together exposes which information is durable and which is calculated. [Review a set of requirements](../guides/review-a-set-of-requirements.md).

## What would count as evidence?

Bertrand Meyer suggests looking for a counterexample when judging verifiability. Wording that rules out an observable result can guide a test before any test has run. The restart test records entries in all three views, restarts the application and compares the entries it gets back. A passing run is verification evidence for those conditions. Validation asks whether preserving that information actually helps a person resume unfinished work. Observing someone return to their list could reveal that they also need a reminder of the next step. The existing test could still pass. [Meyer, *Handbook of Requirements and Business Analysis* (2022), §4.12](https://doi.org/10.1007/978-3-031-06739-6) · [ISO/IEC/IEEE 29148:2018, §§6.5.2–6.5.3](https://www.iso.org/standard/72089.html) · [To-do verification example](../../../examples/todo/specs/requirements/restart.requirement.spec.md#evidence).

## Write a requirement

From the owning system or component directory, run `dotspec new requirement preserve-entries`, using a slug for your requirement. In the task-list example, the owner expects acknowledged changes to survive a restart.

### State the required behavior and its scope

Under **Statement**, say what must survive. Under **Applies to**, identify the subject with a `**Targets:**` link and state the operating conditions. In this case the owner returns to the same functioning database. Explain under **Rationale** what the owner would lose if saved work disappeared. Compare the draft with the owner’s actual decision. A test can verify a precisely stated requirement that the owner never asked for. [Restart conditions](../../../examples/todo/specs/requirements/restart.requirement.spec.md#applies-to)

### State how to judge a result

Try one result that meets the statement and one that violates it. A task returning with a new identity violates this requirement even if the title looks right. If the decision depends on a measurement, describe it under **Criterion → Measure** and give or reference the acceptable **Target**. The example requires zero missing, changed, or unexpected entries. [Worked criterion](../../../examples/todo/specs/requirements/restart.requirement.spec.md#criterion)

### Check the classification and the criterion

If a system quality attribute helps readers find this requirement, add its ID to the frontmatter, for example `quality_attributes: [durability]`. From the directory where you created the draft, run `dotspec check specs/requirements/preserve-entries.requirement.spec.md`. If dotspec reports an unknown attribute, check its spelling or [define it in the governing system](system-quality-attributes.md#define-a-quality-attribute). Link a verification procedure in frontmatter and describe the observations it makes under **Evidence**. When several requirements serve the same goal, [review them together](../guides/review-a-set-of-requirements.md).

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/requirements/<slug>.requirement.spec.md` |
| Required frontmatter | `type: requirement-spec` |
| Optional frontmatter keys | `id`, `quality_attributes`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new requirement` | `Applies to`, `Statement`, `Rationale` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Criterion`, `Derived from`, `Evidence`, `Open questions`, `Refines`, `Related specifications`, `Relies on`, `Specification system`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
