---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/specification-subject.concept.spec.md#specification-subject"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Specification subject

## Purpose

Give a decision or other named part of a specification a stable place for readers to return to while its wording changes.

## State

A subject has a kind, a title, a declaring source and a place within its owner’s scope. A standalone subject is addressed by its file. A named part within it uses the file and a heading or explicit local identifier. Different files can use the same local identifier.

## Actions

[Declare a subject](<#declare-a-subject>) · [Cite the subject](<#cite-the-subject>) · [Revise the subject](<#revise-the-subject>)

### Declare a subject

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-subject.concept.spec.md#declare-a-subject"} -->

Give the subject a name and an authored home. A named entry, such as one stakeholder in a system, retains the identity of its containing source.

### Cite the subject

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-subject.concept.spec.md#cite-the-subject"} -->

Refer to the same home from another passage. Citing an existing promise adds a reference without creating a second promise.

### Revise the subject

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/specification-subject.concept.spec.md#revise-the-subject"} -->

Change its wording in its declaring source. If an address changes, update the referring passages and check them again.

## Operational principles

The booking rule appears under both reservations and room availability. Correct the date in its acceptance case once and rebuild. Readers approaching through either feature arrive at the same corrected case. A second hotel can use the same title for a different rule in another file.

## Related specifications

[Directory membership](<../requirements/list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>) explains where subjects appear. [Editable sources](<../requirements/locate-the-editable-source-of-a-passage.requirement.spec-report.md>) identifies the place to maintain each one.

---

[View source](<../../../../specs/concepts/specification-subject.concept.spec.md#specification-subject>)
