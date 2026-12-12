# System quality attributes

Someone asks whether the personal task list is durable. The answer depends on what the person expects to survive. Retaining the last *acknowledged* change across local sessions matters in the To-do example. Recovering an unsubmitted edit after a browser closes would be a different concern. A **system quality attribute** gives that distinction a name and a definition that authors of requirements for this system can share. [Durability in the personal task list](../../../examples/todo/specs/quality/durability/durability.quality-attribute.spec.md#definition).

## Worked example

To-do defines durability for one person’s saved work. A follow-up cue can change overnight while the saved date stays the same. The definition tells a reviewer which change would matter.

```markdown durability.quality-attribute.spec.md wrap
---
type: quality-attribute-spec
specifications:
  - name: Saved follow-up dates across time zones
    defines: requirements
    source: ../../../tests/acceptance.py#verify_changed_day
    verification:
      - name: Run the acceptance suite on Unix
        source: ../../../tests/acceptance.py#run
verification:
  - name: Recover acknowledged changes after restart
    source: ../../../tests/acceptance.py#verify
---

# Durability

## Definition

Preservation of the owner’s acknowledged decisions between local sessions, including named lists, deadlines, daily selections, the reply expected for a waiting errand and the day chosen for follow-up. The follow-up cue can change overnight even though those decisions survive intact.

The [time-zone cases](#specification.saved-follow-up-dates-across-time-zones) govern what the owner sees when the same saved list is opened on different local days. The suite exercises those cases on Unix.

[Source definition](../../quality-models/personal-data.quality-model.md#durability).

[How SQLite keeps a committed transaction across a crash or power loss](https://www.sqlite.org/atomiccommit.html).
```

[View complete source](../../../examples/todo/specs/quality/durability/durability.quality-attribute.spec.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/quality/durability/durability.quality-attribute.spec-report.md)

## From a quality attribute to a requirement

The example's reusable model describes durability across application stops and starts. Its local definition identifies the work in question as acknowledged work between local sessions. A single definition could classify several commitments about that work. An author looking up requirements classified as *durability* would still have to read each one to learn which behavior is required. [Source definition](../../../examples/todo/specs/quality-models/personal-data.quality-model.md#durability) · [Quality models](quality-models.md).

For example, the restart requirement covers functioning storage and a restart on the same database. Suppose the service restores the same number of entries but moves a completed task back to the open list. The requirement counts changed entries as well as missing or unexpected ones, and permits zero discrepancies. Restoring the count would still violate the requirement. ISO/IEC 25030 distinguishes the selected quality from the conditions, measure and values required for a particular target. ISO/IEC 25020 explains why a measurement result needs a criterion for interpretation. The dotspec format keeps the local definition reusable by placing that decision with the requirement, where an author can express it qualitatively or with a measure and target. [Restart requirement](../../../examples/todo/specs/requirements/restart.requirement.spec.md) · [ISO/IEC 25030:2019, §7.4.2, step 5](https://www.iso.org/standard/72116.html) · [ISO/IEC 25020:2019, §§6.1 and 6.6](https://www.iso.org/standard/72117.html).

A system can also group a specific attribute under a broader one. Grouping durability under reliability, for example, would help a reader browsing reliability find the restart requirement. Preserving the entries through a restart could still take longer than the person can wait. Group membership supplies a route to related requirements. Each commitment keeps its own conditions and criteria.

## Define a quality attribute

### Select or define the term

From the owning system’s directory, run `dotspec new quality-attribute durability` for a term you originate. To start from a reusable definition, preview an adoption with `dotspec new quality-attribute recoverability --from iso-25010-2023 --dry-run`. To adopt several terms together, list their IDs after `new quality-attribute`. Review the terms and any shared parents, then repeat the command without `--dry-run` to create the missing declarations. Edit an existing declaration in place.

### Group the attribute within its owner

Under **Definition**, say which work a person expects to recover in this system. For the task list that includes the last acknowledged state of each errand. Use `subattribute_of` in frontmatter to list the IDs of broader attributes in the same system. From the system directory, run `dotspec check` and follow any missing parent or cycle back to the declaration.

### Check it from a requirement

Add `quality_attributes: [durability]` to the requirement’s frontmatter. Under **Criterion**, describe how to judge the result. From the project root, run `dotspec build` and open the attribute’s report to find the requirements that give the quality concrete meaning. [Durability](../../../examples/todo/specs/quality/durability/durability.quality-attribute.spec.md#definition)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/quality/<id>/<id>.quality-attribute.spec.md` |
| Required frontmatter | `type: quality-attribute-spec` |
| Optional frontmatter keys | `id`, `specifications`, `subattribute_of`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new quality-attribute` | `Definition` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Open questions`, `Related specifications`, `Relies on`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
