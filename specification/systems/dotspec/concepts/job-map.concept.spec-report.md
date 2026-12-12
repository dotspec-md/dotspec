---
generated_by: dotspec
type: concept-spec-report
source: "../../../../specs/concepts/job-map.concept.spec.md#job-map"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Concepts](<../dotspec.system.spec-report.md#concepts>)

# Job map

## Purpose

Make an accomplishment's steps and success criteria inspectable, so people can
discuss what the work involves and how success is judged.

## State

A job description, steps in authored order, optional stage labels, outcomes declared by the job,
and outcomes declared by individual steps. Steps and outcomes can
have explicit IDs for reference.

This state is authored in a job specification. The
[job mapping](<../../../../model/markdown-mapping.md#job>) defines its representation.
The declaring job or step owns the wording. Other jobs and steps can share the same outcome by reference.

## Actions

[Describe the job and its steps](<#describe-the-job-and-its-steps>) · [View the map](<#view-the-map>)

### Describe the job and its steps

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/job-map.concept.spec.md#describe-the-job-and-its-steps"} -->

Edit the job specification to describe the accomplishment, add or reorder steps,
and associate outcomes with the whole job or a particular step. The CLI supplies a starting document and reads the changes the author makes in the file.

### View the map

<!-- dotspec-doc {"type":"concept-action-spec-report","documents":"../../../../specs/concepts/job-map.concept.spec.md#view-the-map"} -->

Read the job's generated page, which presents its steps in authored order with
outcomes beside their owning job or step. A job with no steps still has a page
that explicitly reports their absence. The order expresses the author’s map. A performer can revisit a step or work on several at once.

## Operational principles

Describe a job such as
[Agree on what a change should do](<../jobs/develop-requirements.job.spec-report.md>), then add steps
such as finding out whose problem to solve and evaluating requirements. Attach success
criteria to the relevant steps and read the generated job page. Read the criteria beside each step and compare them with the criteria for success of the entire job.

---

[View source](<../../../../specs/concepts/job-map.concept.spec.md#job-map>)
