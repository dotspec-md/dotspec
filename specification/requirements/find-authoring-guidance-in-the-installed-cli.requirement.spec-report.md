---
generated_by: dotspec
type: requirement-spec-report
source: "../../specs/requirements/offline-authoring-guidance.requirement.spec.md#find-authoring-guidance-in-the-installed-cli"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Requirements](<../dotspec.system.spec-report.md#requirements>)

# Find authoring guidance in the installed CLI

## Statement

A contributor must be able to reach the relevant versioned guidance from a specification type, a question in their own words, or a mapped diagnostic, then read the selected page, section, or worked example offline. The guidance must identify what the contributor needs to carry out its instructions with that installation.

## Applies to

**Targets:** [Authoring](<../components/authoring/authoring.component.spec-report.md>).

### Conditions

Contributors using an installed version of dotspec, including in an empty directory without a project or network connection.

## Criterion

Group the specification types in command help, handbook navigation and the knowledge index in the same reading order.

- **Context** covers systems, domains, jobs and rules.
- **Functionality** covers features and use cases.
- **Requirements** covers requirements, system quality attributes and reusable quality models.
- **Design** covers concepts and components.

A type has one group in the specification model. Authors choose the type when creating the document. They need no additional field to classify it. Omit groups without destinations and keep task guides accessible independently.

Root help identifies the handbook and the list of specification kinds. The help for `dotspec new` and `dotspec list` groups the available kinds, lists each once and explains how to open its handbook topic. A request for `dotspec new <kind> --help` opens a route to that kind's topic. Creating a draft reports its path and a direct reading command. A topic and its synonym open the same destination. A topic consisting of one how-to guide opens that guide directly. Other topics show their ordered destinations with titles, documentation forms and reading commands. Searching by words gives title and topic matches priority over body matches, with repeatable ordering. An exact address opens its destination. An invalid address reports the failed lookup with a route back to browsing.

A section includes its subordinate content. Offline reading commands for linked sections preserve their anchors. Redirecting a whole example reproduces the bundled source. The CLI handbook index and knowledge index lead readers to the same catalog destinations as the installed CLI.

Only the Markdown in `docs/cli-handbook/` and the selected worked examples and model or specification references are available for offline reading. Search and shell completion follow the same publication boundary. A nested handbook page becomes addressable when the CLI is rebuilt. Repository-only citations identify their repository paths. Maintainer pages and plans are excluded from the executable, knowledge bundle and platform archives.

After unpacking a platform archive, a reader can check both example projects without a repository checkout. Include each project's manifest, authored specifications, generated reports and the local sources and procedures those specifications cite.

Required local reading in handbook pages and linked walkthroughs opens in the installed CLI, including the requested heading. A supplemental checkout citation identifies its purpose and checkout prerequisite at the link. Such a citation can be skipped while completing the stated authoring task.

Before an instruction to run a command, the reader can identify the working directory, selected project and files it assumes. When an example uses the dotspec checkout, the guidance identifies how to do the same work in the reader’s own project where applicable. A bundled specification can be read from an empty directory. Inspecting or editing a project uses files in the selected project.

The `quickstart` topic introduces the worked example and how specifications fit together. The website and installed handbook publish the same specification explanations and shared walkthroughs from handbook Markdown. The website can add installation steps and navigation. The installed CLI can start at a page or a diagnostic and follow its required reading offline.

On the website, readers can follow numbered steps in the quickstart, link directly to a step, copy either request from the coding agent guide and expand a check error by symptom. The installed handbook presents those instructions as ordinary Markdown.

Each built-in authoring kind, including reusable quality models, has one shared page in the installed handbook and on the website. Near the top, readers can copy the Markdown for a checked example of that kind. A longer file can appear as a labeled excerpt. Readers can open the complete source and its generated report from the example. The website groups walkthroughs under Worked examples and links to reports in the repository. The homepage pairs a feature source with its built report.

Each page explains the kind, walks an author through drafting and checking it, and ends with the generated format reference. Creating a draft links directly to the authoring section. Standalone guides cover tasks such as reviewing several requirements together. The format reference lists the default file path, frontmatter keys and recognized level-two headings for that revision. It distinguishes the headings in a new draft from those required for parsing. The generated documentation check reports stale examples and reference output.

## Evidence

The [publication check](<../../internal/integration/handbook_test.go>) follows authored local links from outside the checkout and checks supplemental citations against their repository targets. The [offline discovery scenarios](<../../internal/integration/testdata/docs.txtar>) exercise help, topic selection, search, diagnostic lookup, exact destinations, completion and redirection. The [package check](<../../scripts/package-knowledge/test_package.py>) compares index links with the topic catalog.

### Reader exercise

The [handbook reader exercise](<../../docs/maintainers/handbook.md#try-the-guidance-from-an-installation>) asks a contributor to revise a thin job statement and identify what still needs evidence.

## Rationale

A structurally complete draft can still leave the reader guessing about the performer’s circumstances. Authors need guidance while they are writing.

## Supports

[Fewer conflicting interpretations](<../jobs/develop-requirements.job.spec-report.md#fewer-conflicting-interpretations>).

## Requirements

### Linked

- [Help, redirected output and completions](<../../internal/integration/testdata/help.txtar>)
- [Offline guidance](<../../internal/integration/testdata/docs.txtar>)

## Verification

- [Check reading order and coverage of authored document types](<../../scripts/generate-model/test_generate.py#L26>)
- [Find each specification type in the published handbook](<../../scripts/generate/web_test.go#L71>)
- [Compare inline examples with the checked specification sources](<../../scripts/generate/web_test.go#L182>)
- [Follow handbook links outside the checkout](<../../internal/integration/handbook_test.go>)
- [Confirm platform archives contain the example publications and their sources](<../../scripts/check-release/check.py>)
- [Check published guide steps, prompts and troubleshooting choices](<../../scripts/generate/web_test.go#L143>)

## Related specifications

**Feature**

- [Authoring handbook](<../features/authoring-handbook.feature.spec-report.md>)

**Quality attribute**

- [Usability](<../quality/usability/usability.quality-attribute.spec-report.md>)

---

[View source](<../../specs/requirements/offline-authoring-guidance.requirement.spec.md#find-authoring-guidance-in-the-installed-cli>)
