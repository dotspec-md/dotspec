# Features

What makes several behaviors one feature? Someone with a stake in the product can recognize what those behaviors let them do together. In To-do, **Pick up where I left off** lets me save an errand at breakfast and find it again tomorrow. Saving the parcel would do little good if it disappeared when I closed the list. Showing yesterday’s tasks would give me the wrong answer if the books I crossed off still appeared in Open. [Pick up where I left off](../../../examples/todo/specs/features/pick-up-where-i-left-off.feature.spec.md#groups).

That gives the feature a scope a reader can question. Suppose the team adds a count of open tasks to the same screen. A count of three helps someone judge their workload. They could still have no idea which errand they were working on. If selecting the count brought back their last unfinished errand, that behavior would help them resume it. Sharing a screen tells us where the change lives. Its contribution to the returning person’s task tells us whether it belongs in this feature.

IREB's glossary describes features in terms of stakeholder value and explains why one feature can span several requirements. Paschen and Fuchs give a fleet-management example where searching by vehicle category and searching by location belong together because they help someone find a vehicle. Their table also records the increment in which each ability appears. In dotspec, **Groups** records which specifications describe the benefit. The author can link to the same restart requirement from every feature that relies on it, so a change to the guarantee has one place to be made. [IREB, *Glossary of Requirements Engineering Terminology*, v2.2.0, “Feature”](https://cpre.ireb.org/en/downloads-and-resources/glossary?first-letter=F&tag=cpre-glossary) · [Paschen and Fuchs, “Bridging communication gaps with a Feature Tree” (2015), table 2](https://re-magazine.ireb.org/articles/feature-tree) · [To-do restart guarantee](../../../examples/todo/specs/requirements/restart.requirement.spec.md#statement).

## Define a feature

From the owning system or component directory, run `dotspec new feature resume-work`, substituting a slug for your feature. Name the benefit in the title. For **Pick up where I left off**, a returning owner should recognize the errand that still needs attention.

Under **Groups**, link to the use cases and requirements that deliver that benefit. Saving the parcel and recovering it tomorrow both contribute. For each candidate, ask what the owner would lose if that behavior disappeared. An open-task count can be useful and still belong to a different feature.

From the project root, run `dotspec build` and open the feature report in `specification/features/`. Follow the grouped links and try one case that depends on two members at once. [Worked feature](../../../examples/todo/specs/features/pick-up-where-i-left-off.feature.spec.md#groups) · [Review a set of requirements](../guides/review-a-set-of-requirements.md)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/features/<slug>.feature.spec.md` |
| Required frontmatter | `type: feature-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new feature` | `Description`, `Groups` |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Open questions`, `Overview`, `Purpose`, `Related specifications`, `Relies on`, `Specification system`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
