---
generated_by: dotspec
type: system-spec-report
source: "../specs/dotspec.system.spec.md#dotspec"
---
# dotspec

dotspec is a requirements framework and command-line tool for teams that keep their product specification alongside their code. Its generated specification brings together decisions recorded in Markdown, contracts, models and executable examples.

<details>
<summary>On this page</summary>

**Context**\
[Purpose](<#purpose>) · [Overview](<#overview>) · [Goals](<#goals>) · [Stakeholders](<#stakeholders>) · [Jobs](<#jobs>)\
[Scope](<#scope>) · [Domains](<#domains>) · [Environment](<#environment>)

**Functionality**\
[Features](<#features>) · [Use cases](<#use-cases>)

**Requirements**\
[Requirements](<#requirements>) · [Quality Attributes](<#quality-attributes>)

**Design**\
[Concepts](<#concepts>) · [Architecture](<#architecture>)

</details>

<details>
<summary>Browse specifications</summary>

- [Domains](<domains.md>)
- [Glossary](<glossary.md>)
- [Specifications](<specifications.md>)

</details>

## Purpose

Help teams agree on what their software must do and why, preserve those decisions as the software changes, and judge whether it serves the people who rely on it.

## Overview

A hotel has confirmed Room 12 for a guest. Someone else requests the same room for the same night. “Prevent double bookings” sounds clear. Would it be acceptable to cancel the first reservation and give the room to the second guest?

In the [booking desk example](<../docs/cli-handbook/guides/build-your-first-specification.md>), the desk must decline the second request **and keep the original reservation**. The hotel can add an offer to check another room for the second guest while keeping its promise to the first.

The decisions a team would keep if it rebuilt the software form the product’s **intent layer**. A team can start with one requirement, the reason for it and a case that would show a violation. As the specification grows, each independently maintained subject has a Markdown entry point. Several features can rely on the same promise. Its [governing source](<concepts/governing-source.concept.spec-report.md>) can be the Markdown itself, a contract, a model or an executable example.

People and coding agents can follow the [generated specification](<features/specification-reports.feature.spec-report.md>) back to the source of each decision. A reviewer can compare the promise with the procedure for checking it and any results recorded for the revision under review. If the test stops when the second guest sees a decline, the reviewer knows to ask for one more check. Is the first guest still booked?

### Inspiration

[Joel Spolsky](<https://www.joelonsoftware.com/2000/10/02/painless-functional-specifications-part-1-why-bother/>) makes the case for describing behavior while it is still cheap to question. [Hillel Wayne](<https://buttondown.com/hillelwayne/archive/a-sufficiently-comprehensive-spec-is-not/>) offers a test for sufficient detail. Could an implementation satisfy the wording and still disappoint the people it serves? [Chad Fowler’s work on regenerative software](<https://chadfowler.com/regenerative-software/>) asks which decisions should survive the replacement of an implementation.

## Goals

- [Catch misunderstandings before building](<goals.md#catch-misunderstandings-before-building>) — People who depend on the product and people building it can compare what they expect in the same situation and settle differences while the design is easy to change.

- [Make the agreed behavior easy to find](<goals.md#make-the-agreed-behavior-easy-to-find>) — Someone new to a change can find the decision that governs it, understand why it matters and tell which choices the team has left open.

- [Preserve commitments through change](<goals.md#preserve-commitments-through-change>) — A team revising a feature or replacing a component can identify which promises must still hold and make any change to those promises explicit.

- [Know what the evidence establishes](<goals.md#know-what-the-evidence-establishes>) — A team can tell which expectations were checked, on which revision and under what conditions. It can identify what still needs a test or a conversation with the people affected.

## Stakeholders

### Product stakeholder

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/dotspec.system.spec.md#product-stakeholder"} -->

Someone who relies on the product needs to recognize their situation in the proposed behavior and explain what would go wrong. A hotel clerk can explain what a guest understands a confirmation to mean.

### Contributor

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/dotspec.system.spec.md#contributor"} -->

The person writing or revising a specification needs to bring the right people into a decision, record what they agreed and flag what remains uncertain. When a check finds a problem, the contributor needs to know where to correct it.

### Implementer

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/dotspec.system.spec.md#implementer"} -->

The person building a change needs to know which behavior is required and where they can exercise judgment. They need to be able to give a colleague or a coding agent the same account of the work.

### Reviewer

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/dotspec.system.spec.md#reviewer"} -->

The person assessing a proposed change needs to know whose interests are at stake, which sources were considered and what the available evidence supports. They may need to ask for a clearer decision, a different implementation or another check.

### Tool integrator

<!-- dotspec-doc {"type":"system-stakeholder-role-spec-report","documents":"../specs/dotspec.system.spec.md#tool-integrator"} -->

Someone connecting dotspec to a review tool or build pipeline needs a faithful account of the selected material, its sources, the findings and any gaps. A pipeline must be able to tell whether inspection finished before publishing a result.

## Jobs

- [Agree on what a change should do](<jobs/develop-requirements.job.spec-report.md>) — Reach an agreement that lets the people affected and the people building the change predict the same results for the cases that matter.
- [Change a product without losing existing commitments](<jobs/manage-requirements.job.spec-report.md>) — Identify what a proposal affects and agree with the people who rely on the product about which promises to revise and which to keep.
- [Introduce specification management into an existing project](<jobs/adopt-dotspec.job.spec-report.md>) — Make an existing decision easier for the next contributor to find and check while preserving the team’s current sources of authority and development workflow.
- [Judge whether a change meets its requirements](<jobs/judge-whether-a-change-meets-its-requirements.job.spec-report.md>) — Give a recommendation that explains which claims the evidence supports and what still needs checking before we accept the change.
- [Work out which behavior to implement](<jobs/work-out-which-behavior-to-implement.job.spec-report.md>) — Distinguish the results I have to deliver from the design choices I can make, and resolve uncertainties that could change my approach.

## Scope

dotspec covers the authoring framework, the Markdown declarations teams maintain alongside their code, and the CLI that catalogs their governing sources, checks the declarations and references, and builds the navigable specification. Teams keep native specifications in their own formats and use their own tools to assess them. dotspec records the procedures and observations they supply.

### Out of scope

The team decides what to promise and whether to release a change. External tools run tests and evaluate models. A link to a contract establishes where to look. Reading it and deciding whether the implementation conforms require separate work.

## Domains

### [Requirements specification](<domains/requirements-specification.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#requirements-specification"} -->

Deciding what a product must do, under which conditions, and which source governs each decision. A promise can apply to several parts of a product even when one team maintains it.

A team replacing its booking software needs to know that the first reservation must survive a second request. Keeping that promise connected to the right conditions and sources is how dotspec helps [preserve commitments through change](<goals.md#preserve-commitments-through-change>).

### [Requirements verification](<domains/requirements-verification.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#requirements-verification"} -->

Determining what a check establishes about a requirement. Its result depends on what was checked, the revision examined and the conditions of the run.

A successful check of the second guest’s reply leaves the first guest’s reservation in doubt. Showing the difference helps reviewers [know what the evidence establishes](<goals.md#know-what-the-evidence-establishes>).

### [Specification communication](<domains/specification-communication.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#specification-communication"} -->

Explaining a product decision to the people who need to act on it. A reviewer might start with a feature, an implementer with a component, and a stakeholder with a particular situation.

A clerk reading about a refused booking and an engineer changing room allocation need to find the same rule. Dotspec can [make the agreed behavior easy to find](<goals.md#make-the-agreed-behavior-easy-to-find>) without asking either reader to understand the source tree.

### [Specification authoring](<domains/specification-authoring.domain.spec-report.md>) · Core

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#specification-authoring"} -->

Helping people turn an expectation into a decision others can review. Authors choose a useful form, describe a situation and its required outcome, and identify what remains open.

A prompt to describe the state after the second request can expose a missing guarantee while it is still cheap to change. Guidance and examples help teams [catch misunderstandings before building](<goals.md#catch-misunderstandings-before-building>).

### [Source management](<domains/source-management.domain.spec-report.md>) · Supporting

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#source-management"} -->

Locating the material needed for a review, recording what was read and following references to the passages they identify. A reader needs to know when part of that material was unavailable.

A trustworthy report depends on knowing which files were inspected and which were consulted for context. Dotspec needs its own rules for direct references, incomplete drafts and missing targets.

### [Project management](<domains/project-management.domain.spec-report.md>) · Supporting

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#project-management"} -->

Organizing the specifications that a team maintains and publishes together. One repository may contain several projects with independent boundaries and publication settings.

A team must be able to check one change quickly and publish a complete edition without including a neighboring project. Dotspec coordinates those operations around each project’s declared boundary.

### [Command-line interaction](<domains/command-line-interaction.domain.spec-report.md>) · Generic

<!-- dotspec-doc {"type":"domain-assessment-spec-report","documents":"../specs/dotspec.system.spec.md#command-line-interaction"} -->

Requesting an operation from a terminal or script and interpreting its result through output, diagnostics and process status.

People and build tools already rely on familiar conventions for arguments, help, standard streams and exit status. Established command libraries provide those conventions.

## Environment

Contributors edit Markdown in ordinary text editors. Git repositories provide
version history and discovery rules. The CLI communicates through process
arguments, standard streams, and exit statuses.

People read generated Markdown in their repository or editor. A build pipeline can consume a [specification snapshot](<features/model-export.feature.spec-report.md>). Evidence producers supply the results of tests and manual reviews for a selected revision.

## Features

- [Authoring handbook](<features/authoring-handbook.feature.spec-report.md>) — Find guidance and worked examples for the installed version, even offline.
- [Model export](<features/model-export.feature.spec-report.md>) — Give another tool a structured snapshot of the specification, including source locations, relationships and inspection findings.
- [Quality models](<features/quality-models.feature.spec-report.md>) — Choose shared quality definitions, adapt them to a system and find the requirements that express them.
- [Requirements traceability](<features/requirements-traceability.feature.spec-report.md>) — Follow a promise to the need it serves and find the decisions and checks that refer to it.
- [Specification catalog](<features/specification-catalog.feature.spec-report.md>) — Find the Markdown, contract, model or executable case that governs a product decision.
- [Specification checks](<features/specification-checks.feature.spec-report.md>) — Find structural problems, broken references and outdated reports before sharing a change.
- [Specification reports](<features/specification-reports.feature.spec-report.md>) — Read a product’s decisions in context, follow open questions and return to the passages the team maintains.
- [Specification templates](<features/specification-templates.feature.spec-report.md>) — Start a project or draft a specification with prompts for the decisions that belong in it.
- [Verification results](<features/verification-results.feature.spec-report.md>) — Compare recorded outcomes with the revision and conditions under review, including missing and conflicting results.

## Use cases

- [Adopt a quality attribute for a system](<use-cases/adopt-quality-attribute.use-case.spec-report.md>) — Give a system a declaration for a quality that matters to it, so that its requirements can be classified by that quality and its authors can say what the quality means for this system.
- [Build the generated specification](<use-cases/build-generated-specification.use-case.spec-report.md>) — Give readers one navigable Markdown account of a project's specifications that matches the authored sources.
- [Check specifications before committing](<use-cases/check-specifications.use-case.spec-report.md>) — Identify structural problems and missing-content advice in the specifications affected by a proposed change before committing it.
- [Create a specification draft](<use-cases/create-specification.use-case.spec-report.md>) — Obtain an editable starting document for a selected kind of specification.
- [Determine whether verification results apply to a revision](<use-cases/assess-results.use-case.spec-report.md>) — Establish which observations apply to a particular promise under the conditions being reviewed.
- [Discover specification sources](<use-cases/discover-specification-sources.use-case.spec-report.md>) — Find specification files and their directly linked context for review.
- [Document a product decision](<use-cases/document-decision.use-case.spec-report.md>) — Give the team one place to maintain an agreed promise and an example that could disprove it.
- [Export a specification snapshot](<use-cases/export-specification-model.use-case.spec-report.md>) — Obtain a faithful, structured snapshot of a project's specification content for review or consumption by another tool.
- [Find the requirement governing a behavior](<use-cases/find-requirement.use-case.spec-report.md>) — Identify the promise a change must preserve and what the implementer can choose.
- [Identify an unresolved decision](<use-cases/identify-open-decision.use-case.spec-report.md>) — Find a question that needs an answer and explain which behavior depends on it.
- [Identify commitments affected by a change](<use-cases/trace-change.use-case.spec-report.md>) — Find the decisions and checks to revisit before changing a shared rule.
- [Locate an executable specification](<use-cases/locate-executable-specification.use-case.spec-report.md>) — Find the exact executable case or suite that governs the behavior being changed.
- [Prepare a change for review](<use-cases/prepare-specifications.use-case.spec-report.md>) — Give reviewers a readable account of proposed behavior and its related sources.
- [Resolve specification problems](<use-cases/resolve-findings.use-case.spec-report.md>) — Correct a finding and establish whether the affected specification is ready to share.
- [Review a change against its requirements](<use-cases/review-change.use-case.spec-report.md>) — Decide whether a proposed implementation preserves the agreed behavior and explain what remains uncertain.
- [Review proposed product behavior](<use-cases/review-behavior.use-case.spec-report.md>) — Decide whether a proposed response protects the people affected by it.
- [Start a specification project](<use-cases/start-specification-project.use-case.spec-report.md>) — Declare a directory as a specification project with a named root system, so that later checks and builds know which specifications belong together.

## Requirements

- [Adopt dotspec in an existing project](<requirements/adopt-dotspec-in-an-existing-project.requirement.spec-report.md>) — A contributor must be able to publish a useful first specification with the default manifest, preserving the authority of existing requirements, procedures and build tooling. …
- [Advice permits a successful check](<requirements/advice-permits-success.requirement.spec-report.md>) — When a completed check reports only advisory findings, dotspec must return exit status zero.
- [Associate verification procedures with a promise](<requirements/associate-verification-procedures-with-a-promise.requirement.spec-report.md>) — Show each procedure by name beside the promise it assesses and group observations under the corresponding procedure.
- [Connect requirements to system qualities](<requirements/connect-requirements-to-system-qualities.requirement.spec-report.md>) — Resolve each classification against that system’s declarations. Identify missing attributes so a contributor can correct the reference or adopt the intended term.
- [Continue checking after a structural error](<requirements/continue-after-invalid-spec.requirement.spec-report.md>) — When a discovered specification contains a structural error, dotspec must continue inspecting the remaining discovered specifications.
- [Diagnostic severity is available without styling](<requirements/diagnostic-severity.requirement.spec-report.md>) — Every diagnostic must identify its severity using a text label independently of terminal styling.
- [Direct coding agents to the current specification](<requirements/direct-coding-agents-to-the-current-specification.requirement.spec-report.md>) — After creating the manifest and root system, initialize a project-owned System specification section in the project root’s AGENTS.md once by default. …
- [Distinguish applicable verification results](<requirements/distinguish-applicable-verification-results.requirement.spec-report.md>) — Identify an observation as matching only when its procedure belongs to that subject, its product revision and conditions equal the selection and any selected specification revision also matches. …
- [Distinguish governing sources from contextual references](<requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>) — The inventory must preserve who declared a source, what it defines, which procedures assess it and where it was cited for context. …
- [Find a decision without knowing the repository layout](<requirements/find-a-decision-without-knowing-the-repository-layout.requirement.spec-report.md>) — The reader must be able to follow named links from a system report to a relevant requirement, identify when it applies and reach its editable source without a repository search, diagram or pointer device.
- [Find authoring guidance in the installed CLI](<requirements/find-authoring-guidance-in-the-installed-cli.requirement.spec-report.md>) — A contributor must be able to reach the relevant versioned guidance from a specification type, a question in their own words, or a mapped diagnostic, then read the selected page, section, or worked example offline. …
- [Find direct references to a source](<requirements/find-direct-references-to-a-source.requirement.spec-report.md>) — Return the direct incoming references in the file’s enclosing project, using the invoking project for a shared file outside a project. …
- [Follow declared relationships in both directions](<requirements/follow-declared-relationships-in-both-directions.requirement.spec-report.md>) — Let readers follow a declared relationship to its destination and return to the passage that made the connection. …
- [Get faster feedback on one edited requirement](<requirements/get-faster-feedback-on-one-edited-requirement.requirement.spec-report.md>) — A contributor must receive a completed focused check of the task search requirement sooner than a check of the entire example under the comparison below.
- [Identify missing results for the selected assessment](<requirements/identify-missing-results-for-the-selected-assessment.requirement.spec-report.md>) — Identify the selected revision beside each declared procedure that lacks a matching observation. Omit the missing-result message when there is no selection.
- [Identify one local root system](<requirements/identify-one-local-root-system.requirement.spec-report.md>) — A project declaring systems must have one local root. …
- [Identify outdated specification reports](<requirements/identify-outdated-specification-reports.requirement.spec-report.md>) — Compare the generated specification with the expected output from the current sources without changing files during a check. …
- [Identify the governing source of a decision](<requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>) — Readers must be able to reach the decision from the declaring subject and from the applicable directory, whether it lives in authored Markdown or a native contract, model or executable suite.
- [Inspection preserves source material](<requirements/inspection-preserves-source.requirement.spec-report.md>) — Inspection must leave source-file contents and paths unchanged, without creating, deleting, or renaming source files.
- [Isolate specification projects in a workspace](<requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>) — Each dotspec.yaml declares the name of the specification project rooted in its directory. …
- [List the subjects that apply to each part](<requirements/list-the-subjects-that-apply-to-each-part.requirement.spec-report.md>) — Include each subject once per applicable directory, preserving distinct subjects with the same title. …
- [Locate the editable source of a passage](<requirements/locate-the-editable-source-of-a-passage.requirement.spec-report.md>) — Let a reader open the authored source at the heading responsible for the text they are reading.
- [Locate the reference that needs correction](<requirements/locate-the-reference-that-needs-correction.requirement.spec-report.md>) — The finding must identify the referring location and the address that failed so the contributor can correct the reference from the report.
- [Look up a term in its defining context](<requirements/look-up-a-term-in-its-defining-context.requirement.spec-report.md>) — Lead readers to the definition in the intended vocabulary, including when contexts use the same word differently.
- [Navigate the generated specification](<requirements/navigate-the-generated-specification.requirement.spec-report.md>) — Publish a deterministic Markdown specification with one entry point. …
- [Orient readers on a specification page](<requirements/orient-readers-on-a-specification-page.requirement.spec-report.md>) — Open system and component reports with the subject’s name and authored description. …
- [Preserve conflicting verification results](<requirements/preserve-conflicting-verification-results.requirement.spec-report.md>) — Retain every observation with its outcome, product revision, conditions, specification revision when supplied and link to the observation. …
- [Preserve source and represented content in specification snapshots](<requirements/model-source-fidelity.requirement.spec-report.md>) — Export must preserve the meaning and order of authored Markdown, including conditions, criteria, reference destinations, and the locations of unsupported or malformed content. …
- [Preserve the meaning of a published requirement](<requirements/preserve-the-meaning-of-a-published-requirement.requirement.spec-report.md>) — Present the authored statement, applicability, conditions and acceptance criteria together in full at the canonical destination. …
- [Reject initialization at an existing target](<requirements/reject-existing-target.requirement.spec-report.md>) — If the project manifest, root system source or requested new specification already exists, the command must leave it intact and exit unsuccessfully. …
- [Repeated inspections produce equivalent reports](<requirements/repeatable-inspection.requirement.spec-report.md>) — Repeated inspections must produce equivalent structured reports, including the ordering of array elements.
- [Resolve references to files and definitions](<requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>) — Check direct local references against the addressed file and, for supported fragments, the indicated heading, identifier or native definition. …
- [Reuse a quality definition in a system](<requirements/reuse-a-quality-definition-in-a-system.requirement.spec-report.md>) — Create a local declaration that cites the chosen term and includes its definition. Supply missing parents while preserving the system’s existing declarations and grouping.
- [Show each system’s assessment of a domain](<requirements/show-each-system-s-assessment-of-a-domain.requirement.spec-report.md>) — Keep the domain definition independent and show its strategic role in the context of each assessing system.
- [Show the parts and interactions of a system](<requirements/show-the-parts-and-interactions-of-a-system.requirement.spec-report.md>) — Distinguish what a system contains from what its parts communicate with and which contracts they depend on.
- [Start an editable specification in the chosen format](<requirements/start-an-editable-specification-in-the-chosen-format.requirement.spec-report.md>) — Provide one Markdown starting point per kind and report its path and installed authoring guide. …
- [Surface unresolved decisions across the project](<requirements/surface-unresolved-decisions-across-the-project.requirement.spec-report.md>) — Direct readers from the project’s entry point to the open questions in its locally authored specifications, including those for other systems. …
- [Upgrade the installed CLI](<requirements/upgrade-the-installed-cli.requirement.spec-report.md>) — A contributor must be able to preview and apply a verified upgrade of the running standalone installation or learn how to update a copy installed another way.
- [Write and revise a first requirement](<requirements/write-and-revise-a-first-requirement.requirement.spec-report.md>) — A contributor on macOS, Linux or Windows must be able to install the native CLI for their supported architecture and write, build, check and revise a first requirement without a repository checkout.

### Linked

- [Adoption into the nearest system, refusal of a declared attribute and parent reuse](<use-cases/adopt-quality-attribute.use-case.sources.md#adoption-into-the-nearest-system-refusal-of-a-declared-attribute-and-parent-reuse>)
- [Advice on assumptions without Basis or Applicability and interfaces without a contract link](<use-cases/check-specifications.use-case.sources.md#advice-on-assumptions-without-basis-or-applicability-and-interfaces-without-a-contract-link>)
- [Create and inspect](<use-cases/create-specification.use-case.sources.md#create-and-inspect>)
- [Diagnostics and exit statuses](<use-cases/check-specifications.use-case.sources.md#diagnostics-and-exit-statuses>)
- [Export and offline validation](<use-cases/export-specification-model.use-case.sources.md#export-and-offline-validation>)
- [Focused and project-wide checks of draft and malformed use cases](<use-cases/check-specifications.use-case.sources.md#focused-and-project-wide-checks-of-draft-and-malformed-use-cases>)
- [Help, redirected output and completions](<requirements/find-authoring-guidance-in-the-installed-cli.requirement.sources.md#help-redirected-output-and-completions>)
- [Offline guidance](<requirements/find-authoring-guidance-in-the-installed-cli.requirement.sources.md#offline-guidance>)
- [Preview, bundled and local models, and a term with two parents](<use-cases/adopt-quality-attribute.use-case.sources.md#preview-bundled-and-local-models-and-a-term-with-two-parents>)
- [Repository discovery](<use-cases/check-specifications.use-case.sources.md#repository-discovery>)
- [Source inventory and incoming declarations](<use-cases/discover-specification-sources.use-case.sources.md#source-inventory-and-incoming-declarations>)
- [Starting a project, refusing to overwrite, and starting one inside another](<use-cases/start-specification-project.use-case.sources.md#starting-a-project-refusing-to-overwrite-and-starting-one-inside-another>)

## Quality Attributes

- [Accessibility](<quality/usability/accessibility/accessibility.quality-attribute.spec-report.md>) — How effectively people can read and navigate the specification and interpret command results with different ways of accessing text, including a keyboard, screen reader or unstyled terminal.
- [Diagnosability](<quality/usability/diagnosability/diagnosability.quality-attribute.spec-report.md>) — How effectively findings help contributors understand and locate specification problems.
- [Performance](<quality/performance/performance.quality-attribute.spec-report.md>) — The time and computing resources required to perform operations under stated workloads.
- [Reliability](<quality/reliability/reliability.quality-attribute.spec-report.md>) — How consistently dotspec performs its intended operations under stated conditions.
- [Repeatability](<quality/reliability/repeatability/repeatability.quality-attribute.spec-report.md>) — Whether equivalent inspections under unchanged conditions produce equivalent reports.
- [Responsiveness](<quality/performance/responsiveness/responsiveness.quality-attribute.spec-report.md>) — How long someone waits from requesting an operation to receiving a usable result. …
- [Source fidelity](<quality/reliability/source-fidelity/source-fidelity.quality-attribute.spec-report.md>) — How faithfully a report or exported model conveys the content, qualifications, relationships and origins of the material it represents. …
- [Source preservation](<quality/reliability/source-preservation/source-preservation.quality-attribute.spec-report.md>) — Whether operations leave authored files, paths and content intact outside the changes the contributor requested. …
- [Usability](<quality/usability/usability.quality-attribute.spec-report.md>) — How effectively people can record a decision, find its source, understand what it requires and review the evidence for a change. …

## Concepts

- [Command invocation](<concepts/cli-interaction.concept.spec-report.md>) — Let a person or program submit an operation and determine its outcome through a consistent process interface.
- [Generated specification](<concepts/generated-specification.concept.spec-report.md>) — Give readers one navigable edition of the team’s decisions with routes back to the material that defines them.
- [Governing source](<concepts/governing-source.concept.spec-report.md>) — Tell an implementer which account of a decision the team maintains as authoritative.
- [Job map](<concepts/job-map.concept.spec-report.md>) — Make an accomplishment's steps and success criteria inspectable, so people can discuss what the work involves and how success is judged.
- [Specification inspection](<concepts/specification-inspection.concept.spec-report.md>) — Make structural problems and missing-content advice visible within an explicit inspection scope, so contributors can decide what to revise.
- [Specification project](<concepts/specification-project.concept.spec-report.md>) — Give a team a boundary within which it can inspect and publish a specification independently.
- [Specification relationship](<concepts/specification-relationship.concept.spec-report.md>) — Explain how two subjects depend on one another so a reader can follow a decision in either direction.
- [Specification subject](<concepts/specification-subject.concept.spec-report.md>) — Give a decision or other named part of a specification a stable place for readers to return to while its wording changes.
- [Verification assessment](<concepts/verification-assessment.concept.spec-report.md>) — Help a reviewer tell what was checked for the exact change under consideration.

## Architecture

```mermaid
flowchart LR
    subgraph owner["dotspec"]
        n1["Source inspection"]
        n2["Command line"]
        n3["Authoring"]
        n4["Specification model"]
        n5["Project operations"]
        n6["Report publisher"]
        n7["Verification assessment"]
        n8(["Commands and results"])
        n9(["Specification snapshot"])
        n10(["Verification observations"])
        n2 ---|interacts with| n5
        n2 ---|interacts with| n3
        n2 ---|interacts with| n4
        n2 ---|contract| n8
        n3 ---|interacts with| n4
        n4 ---|interacts with| n1
        n4 ---|contract| n9
        n5 ---|interacts with| n3
        n5 ---|interacts with| n1
        n5 ---|interacts with| n4
        n5 ---|interacts with| n7
        n5 ---|interacts with| n6
        n6 ---|interacts with| n4
        n6 ---|interacts with| n7
        n7 ---|interacts with| n4
        n7 ---|contract| n10
    end
```

### Components

- [Authoring](<components/authoring/authoring.component.spec-report.md>) — Provides editable starting points, adopted quality definitions and guidance from the installed version.\
  Domains: [Specification authoring](<domains/specification-authoring.domain.spec-report.md>) · Core
- [Command line](<components/command-line/command-line.component.spec-report.md>) — Translates requests from people and scripts into operations and presents findings, output and exit status.\
  Domains: [Command-line interaction](<domains/command-line-interaction.domain.spec-report.md>) · Generic
- [Project operations](<components/project-operations/project-operations.component.spec-report.md>) — Selects the project, coordinates checks and exports, and publishes an edition from the same inputs a project check would compare.\
  Domains: [Project management](<domains/project-management.domain.spec-report.md>) · Supporting
- [Report publisher](<components/report-publisher/report-publisher.component.spec-report.md>) — Builds linked Markdown reports and checks the published pages against the expected edition.\
  Domains: [Specification communication](<domains/specification-communication.domain.spec-report.md>) · Core
- [Source inspection](<components/source-inspection/source-inspection.component.spec-report.md>) — Finds specifications in scope, checks their structure and records where each direct reference leads.\
  Domains: [Source management](<domains/source-management.domain.spec-report.md>) · Supporting
- [Specification model](<components/specification-model/specification-model.component.spec-report.md>) — Represents inspected material as a source-backed snapshot and resolves the relationships needed for review.\
  Domains: [Requirements specification](<domains/requirements-specification.domain.spec-report.md>) · Core
- [Verification assessment](<components/verification-assessment/verification-assessment.component.spec-report.md>) — Compares observations with the requested revision and conditions for each procedure that checks a promise.\
  Domains: [Requirements verification](<domains/requirements-verification.domain.spec-report.md>) · Core

### Interfaces

- [Commands and results](<interfaces/commands-and-results.interface.spec-report.md>) — People and scripts select a project and operation, then read the output, diagnostics and exit status. …
- [Specification snapshot](<interfaces/specification-snapshot.interface.spec-report.md>) — Tools can read a structured account of the selected sources, their relationships and any gaps in the inspection.
- [Verification observations](<interfaces/verification-observations.interface.spec-report.md>) — An evidence producer can supply a selection and the outcomes of individual procedures for a build. …

---

[View source](<../specs/dotspec.system.spec.md#dotspec>) · [Quality models](<quality-models.md>)
