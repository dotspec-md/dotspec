---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/glossary-navigation.requirement.spec.md#look-up-a-term-in-its-defining-context"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Look up a term in its defining context

## Statement

Lead readers to the definition in the intended vocabulary, including when contexts use the same word differently.

## Applies to

**Targets:** [Report publisher](<../components/report-publisher/report-publisher.component.spec-report.md>).

### Conditions

Terms from inline and imported glossaries in a generated specification.

## Criterion

Open a term from the topic index through its native heading. Each definition shows its plain topic labels, any model reference and the first source link for its file on a single line. Distinguish duplicate terms by context. Follow a relationship between terms in either direction and recover its statement and examples at the declaring entry.

## Rationale

Two teams can use the same word for different events. The definition determines which rule applies.

## Supports

[Fewer conflicting interpretations](<../jobs/develop-requirements.job.spec-report.md#fewer-conflicting-interpretations>) and [Fewer accidental constraints](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#fewer-accidental-constraints>).

## Verification

- [Read related terms in different contexts](<../../../../internal/cli/glossary_test.go#L116>)
- [Import a shared glossary](<../../../../internal/cli/glossary_test.go#L14>)

## Related specifications

**Feature**

- [Specification reports](<../features/specification-reports.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../../../specs/requirements/glossary-navigation.requirement.spec.md#look-up-a-term-in-its-defining-context>)
