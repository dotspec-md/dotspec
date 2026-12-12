---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/specification-relationship.concept.spec.md#specification-relationship"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Specification relationship

## Purpose

Explain how two subjects depend on one another so a reader can follow a decision in either direction.

## State

A relationship has an originating passage, a role and a target. Its occurrence retains the address the author supplied and the outcome of resolving it. Two links between the same subjects can mean different things. A citation in prose supplies context. A link under Groups tells the reader which behavior a feature brings together.

## Actions

[Connect subjects](<#connect-subjects>) · [Trace a connection](<#trace-a-connection>) · [Remove a connection](<#remove-a-connection>)

### Connect subjects

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-relationship.concept.spec.md#connect-subjects"} -->

Link a feature to a requirement under Groups or to a desired outcome under Supports. The section and its author determine the meaning.

### Trace a connection

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-relationship.concept.spec.md#trace-a-connection"} -->

Follow the link to the target or inspect the direct incoming references to its file. Inspect the referring passage before inferring consequences.

### Remove a connection

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-relationship.concept.spec.md#remove-a-connection"} -->

Remove the authored link and rebuild. The corresponding reverse route disappears. Independently declared links and the target survive.

## Operational principles

A room search feature and a reservation feature both rely on the same rule. Retiring room search removes one reason to visit the rule. The other still applies. Before changing the rule, follow the remaining references and ask whether any unrecorded consumers depend on it.

## Related specifications

[Tracing a change](<../use-cases/trace-change.use-case.spec-report.md>) uses [direct incoming references](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>) and [published relationships](<../requirements/follow-declared-relationships-in-both-directions.requirement.spec-report.md>).

---

[View source](<../../../../specs/concepts/specification-relationship.concept.spec.md#specification-relationship>)
