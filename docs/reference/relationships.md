# Relationships

A Markdown link gives the reader a route. Its position tells dotspec whether it also declares a relationship. Start with the decision that depends on another subject. Link to its source file or a named heading in the appropriate section.

| Question | Where to write it | Destination |
| --- | --- | --- |
| Which behavior does the feature include? | Feature → Groups | A use case, requirement, concept, concept use, synchronization or interface |
| Why is the work valuable? | Supports | A goal, job, job step, desired outcome or use case |
| Which decision led to this one? | Derived from | The earlier decision or source of the need |
| What does this requirement make more specific? | Requirement → Refines | A broader requirement |
| Which fact does this decision depend on? | Relies on | An assumption |
| What must satisfy this requirement? | Applies to → **Targets** | Each applicable subject, such as a system or component |
| Where does this part belong? | Part of | The immediate parent system or component |
| Which parties interact? | Interacts with | The other system or component |
| What is the system’s assessment? | System → Domain strategy | A domain linked in a level-three heading |
| What work does this part do? | Domain responsibilities | A domain linked in the explanation of the work |

These are common uses. Each authoring guide lists the headings accepted for its own specification type. The [specification model](specification-model.md#references-and-semantic-relationships) describes how the exported representation preserves each occurrence.

## Example

In `specs/features/finish.feature.spec.md`, the feature can group an independently maintained requirement.

```markdown
## Groups

- [Preserve tasks across restart](../requirements/restart.requirement.spec.md).
```

The requirement still has one source when several features group it. A link in a rationale can explain why restarting matters without adding a member to the feature. After a build, open the feature and follow the requirement back to the feature.

## Source declarations

Use `specifications` in YAML to name a definition in another format. Use `verification` to associate a check with the current subject or with a particular named definition. [Catalog a specification](../cli-handbook/guides/catalog-a-specification.md) shows both forms.
