---
type: requirement-spec
quality_attributes: [usability]
verification:
  - name: Read related terms in different contexts
    source: ../../internal/cli/glossary_test.go#TestVocabularyContextsTopicsAndRelationships
  - name: Import a shared glossary
    source: ../../internal/cli/glossary_test.go#TestSharedGlossarySources
---

# Look up a term in its defining context

## Applies to

**Targets:** [Report publisher](../../internal/specdoc/specs/report-publisher.component.spec.md).

### Conditions

Terms from inline and imported glossaries in a generated specification.

## Statement

Lead readers to the definition in the intended vocabulary, including when contexts use the same word differently.

## Criterion

Open a term from the topic index through its native heading. Each definition shows its plain topic labels, any model reference and the first source link for its file on a single line. Distinguish duplicate terms by context. Follow a relationship between terms in either direction and recover its statement and examples at the declaring entry.

## Rationale

Two teams can use the same word for different events. The definition determines which rule applies.

## Supports

[Fewer conflicting interpretations](../jobs/develop-requirements.job.spec.md#fewer-conflicting-interpretations) and [Fewer accidental constraints](../jobs/interpret-requirements.job.spec.md#fewer-accidental-constraints).
