# Quality models

Suppose a parcel locker comes back online after an outage but has forgotten which compartments hold parcels. The operator who tracks uptime and the courier who needs to retrieve a parcel can give different accounts of how well the locker works. A **quality model** gives them shared terms for the properties they care about. Naming more than one property helps them see what a single observation can miss.

## Worked example

A task list and an expense journal can share the term *durability*. The model gives it an ID that each project can adopt. Each project still needs to say which changes count as acknowledged.

```markdown personal-data.quality-model.md wrap
---
type: quality-model
---
# Personal data quality

## Description

A task list and an expense journal both hold decisions a person expects to find again. Use durability to ask which acknowledged records and revisions survive an interruption. Each tool chooses the records and interruptions its own requirements cover.

## Sources

Adapted from recoverability in [ISO/IEC 25010:2023, §3.5.4](https://www.iso.org/standard/78176.html), which covers recovering the data directly affected by an interruption and re-establishing the system's desired state, and from [Q42 durability](https://quality.arc42.org/qualities/durability), under which a committed transaction survives system failures such as a power outage. This model keeps only the retention of changes a person sees acknowledged, so tools can discuss it apart from restoring a service or committing a transaction.

## Quality attributes

### Durability

**ID:** durability

The ability to retain acknowledged changes when the application stops and starts again.
```

[View complete source](../../../examples/todo/specs/quality-models/personal-data.quality-model.md) · [View generated report](../../../examples/todo/specification/systems/personal-task-list/quality-models/personal-data-quality.quality-model-report.md)

## How do related qualities differ?

In the ISO/IEC 25010:2023 product quality model, *availability* and *recoverability* are both aspects of reliability. The first concerns readiness for use when needed. The second concerns restoring affected data and the intended system state after disruption. Measuring how soon the locker accepts requests tells the team little about whether it can still associate a parcel with its compartment. This edition organizes product quality under nine characteristics, each with more specific terms that can prompt such questions. [ISO/IEC 25010:2023, §§3.5.2, 3.5.4 and 4.1–4.2](https://www.iso.org/standard/78176.html).

## What can two systems share?

A dotspec model can draw on an international standard or a concern familiar to a few projects. Its ISO starter uses the standard's categories with original prompts for authors. The much smaller *Personal data quality* model names durability for tools that keep a person's work between sessions. Either kind gives a team a vocabulary to select from. The locker team still has to identify which records matter, which interruptions to cover and what recovery it will accept. ISO/IEC 25030 treats selecting a characteristic and specifying a requirement with its measure and acceptance criteria as distinct decisions. [Personal data quality](../../../examples/todo/specs/quality-models/personal-data.quality-model.md) · [ISO/IEC 25030:2019, §7.4.2, steps 2–5](https://www.iso.org/standard/72116.html).

Applying a model in dotspec copies selected attributes and their ancestors into the system as independent declarations. That lets a team tailor a definition to its product. If a later edition broadens the reusable definition, a team can review whether to adopt that change without silently changing the meaning of existing classifications. A requirement draws its labels from its own system's declarations. The acceptable result belongs with that requirement. [System quality attributes](system-quality-attributes.md).

## Define a quality model

From the project directory, run `dotspec list quality-model` to see the available project models. Read the bundled model with `dotspec docs quality-models/iso-25010-2023`. If its terms already fit, [adopt them directly](system-quality-attributes.md#select-or-define-the-term).

### Set the scope and basis

If a shared vocabulary is missing, run `dotspec new quality-model team-quality`, using your chosen slug. Identify the systems the vocabulary serves under **Description**, and record its **Edition** and **Sources**. For example, a task list and an expense tracker might both need a term for keeping acknowledged work available.

### Define and group the shared terms

Under **Quality attributes**, give each term a level-three heading, a unique ID such as `**ID:** durability`, and a definition each team can apply. A narrower term can name its parent IDs on a `**Sub-attribute of:**` line. Run `dotspec check` from the project root to find missing parents or cycles. Test the definition against an entry and a receipt. Each team can then [adopt the term for its system](system-quality-attributes.md#select-or-define-the-term). [Personal data quality](../../../examples/todo/specs/quality-models/personal-data.quality-model.md)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/quality-models/<slug>.quality-model.md` |
| Required frontmatter | `type: quality-model` |
| Optional frontmatter keys | `id` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new quality-model` | `Description`, `Edition`, `Sources`, `Quality attributes` |
| Other recognized level-two headings | `Open questions` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
