# Contributing

When changing a domain concept, an authoring convention, or a quality check,
start with [Maintaining the handbook](docs/maintainers/handbook.md). It points
to the owning text, the sources behind each choice, and examples for review.

Install [mise](https://mise.jdx.dev), then run these commands from the repository root:

```sh
mise trust
mise install
mise run model-setup
mise run check
```

`mise.toml` pins Go, golangci-lint, GoReleaser, and the Python version used for
model generation. `model-setup` explicitly installs the locked LinkML toolchain
in the ignored `.venv-model/` environment. The CLI itself runs entirely in Go.
Runtime and test dependencies
are pinned in `go.mod` and `go.sum`. Git is required for repository discovery and
integration tests. Every push to main runs the full check on Ubuntu. The release workflow runs the Go tests on macOS and Windows and fuzzes the parsers on Ubuntu.
Git attributes keep text files at LF line endings on every platform so formatting
and generated-file checks compare the same bytes.

`mise tasks` lists every task with its description, which [mise.toml](mise.toml)
owns. The `depends` of its `check` task are the steps of the full gate. Pass CLI
arguments after `--`, as in `mise run run -- list job`. [Releasing](docs/maintainers/releasing.md)
covers `snapshot`.

`check` is read-only. It fails on generated-file drift and asks you to regenerate;
it does not stage changes or install Git hooks. Run focused tests while iterating,
then use the pre-push checks when landing a change.

## Documentation

This repository is the source of truth for the public docs at `dotspec.md`. Mintlify publishes the [`mintlify/` directory](mintlify/) from `main`. Whether you use a local editor or Mintlify’s editor, land the change in this repository to publish it.

| What are you changing? | Where to edit |
| --- | --- |
| Website landing page, installation controls, or navigation | Edit the MDX page under [`mintlify/`](mintlify/) or the navigation in [`docs.json`](mintlify/docs.json). The **Specification types** tab and the CLI’s **Command reference** group are generated. Change their [specification groups](model/README.md#specification-groups) in LinkML. Site-wide styles live in [`style.css`](mintlify/style.css). |
| Shared explanations, quickstart, authoring guides, and troubleshooting | Edit the [CLI handbook](docs/cli-handbook/README.md). The CLI ships these guides offline. Run `mise run generate` to refresh their web pages, including the [quickstart](mintlify/get-started/first-requirement.mdx). Each generated page names its source. |
| Commands, flags, or command output examples | Edit the Cobra command or example and run `mise run generate` to refresh the [CLI reference](docs/reference/cli.md) and [command examples](docs/reference/command-examples.md), along with every public command page in `mintlify/cli/`. |
| A worked example | Edit the original file in [Booking desk](examples/booking-desk/) or [To-do](examples/todo/). Run `mise run generate` to refresh the reports, handbook examples and homepage. Run `mise run example-check` to verify the examples. See [how to select a file or excerpt](docs/maintainers/handbook.md#distribute-the-same-guides). |

The [website generator](scripts/generate/web.go) publishes the handbook, selected [technical references](docs/reference/) and every public command. Edit the **Worked examples** group in [docs.json](mintlify/docs.json) to organize walkthroughs. Add a shared guide to both the [offline topics](docs/cli-handbook/topics.json) and the appropriate site tab. Links between published pages stay on the site. Links to authored sources, generated reports, tests and code go to GitHub. Run `mise run generated-check` to check for drift.

Use ordinary Markdown for shared instructions and link to repository sources by relative path. The CLI supplies offline reading commands. The web generator resolves the same links to web destinations and can add presentation such as tabs or installation controls. Add a topic destination in [topics.json](docs/cli-handbook/topics.json) to make shared material discoverable. The website sidebar and the CLI's first page after creating a draft can have different orders.

The website builds from `main`. An installed CLI carries the handbook from its own revision. The public quickstart names the release selected by the two installer redirects in [docs.json](mintlify/docs.json). The web docs workflow runs the rendered quickstart's commands with that released binary. To run the same check locally, use `python3 scripts/check-release/quickstart.py --binary /absolute/path/to/dotspec`.

For website changes, run the same checks as the web docs workflow from the repository root.

```sh
cd mintlify
npm exec --yes --package=mint@4.3.97 -- mint validate
npm exec --yes --package=mint@4.3.97 -- mint broken-links --check-anchors --check-redirects
```

Use the [documentation map](docs/README.md) to find other topics. The [handbook maintenance guide](docs/maintainers/handbook.md#changing-a-reference) lists the inputs and regeneration commands for generated references and examples.

## Architecture

Start with the [system report](specification/dotspec.system.spec-report.md#architecture). It names seven components. The [domain assessments](specification/dotspec.system.spec-report.md#domains) explain why dotspec invests in each area. A domain describes work, a component takes responsibility for some of it, and a Go package groups related code. A package can support more than one component.

| Component | Where to change it | What it hands to the next step |
| --- | --- | --- |
| Command line | `main.go` owns process exit. [Command setup](internal/cli/cli.go) owns Cobra, terminal help, argument checking, result formatting and exit codes. | An operation, its arguments and the effective working directory. |
| Project operations | [Project selection](internal/project/scope.go), [inspection](internal/project/inspection.go) and [publication](internal/project/publication.go) coordinate work without a command parser. | A scoped result. A whole-project check compares the edition that a build would install. |
| Authoring | The [kind registry](internal/speckinds/speckinds.go) pairs each layout and inspection type with its writer, listing policy and metadata fields. [Quality adoption](internal/qualitymodel/apply/apply.go) can produce several declarations. [Handbook lookup](internal/guide/guide.go) supplies the installed guidance. | An editable source, a list of declarations or decisions about adopting terms. |
| Source inspection | [Project checks](internal/check/check.go) and [focused checks](internal/check/focused.go) accept type integrations. [Source inventory](internal/check/sources.go) retains selected files and the direct context read for them. | Located diagnostics, completion status and the acquired material. |
| Specification model | [Export](internal/model/export.go) maps the acquired material. [Specification](internal/model/specification.go) indexes decisions for review. [Validation](internal/model/validation.go) checks saved snapshots. | A source-backed snapshot and typed queries about subjects, relationships, scope and procedures. |
| Verification assessment | [Evidence input](internal/verification/evidence.go) reads observations. [Assessment](internal/verification/assessment.go) compares them with each declared procedure, revision and set of conditions. | Matching and other observations, including competing results and gaps. |
| Report publisher | [Planning](internal/specdoc/plan.go) places subjects and anchors. [Rendering](internal/specdoc/render.go) produces Markdown. [Source contracts](internal/specdoc/contracts.go) specify what must survive. [File operations](internal/specdoc/files.go) compare or install an edition. | Pages with source links and a record of differences or changes. |

### Follow one inspection through publication

1. Project operations select the enclosing project. A file or subtree can be checked separately. Only a whole project can supply a complete edition. A workspace check processes its projects independently.
2. `check.InspectSources` acquires the material once. `model.ExportInspection` consumes that inventory. Keep source text, locations, unresolved passages and selection status together. A file reached by a direct link is context unless independently selected.
3. `model.NewSpecification` builds the same navigation from a live inspection or saved snapshot. [Root validation](internal/model/project.go) runs on the resolved system relationships of a complete project even when publication is disabled. Keep the project rule here so checks, source inventories, snapshot exports and builds agree. Use [obligation scopes](internal/model/boundaries.go) for a part’s requirements and rules. These stop at a separately specified system and include explicit applicability. Grouping a requirement under a feature leaves its owner unchanged.
4. `verification.Assess` matches observations to project-relative addresses from [the declarations](internal/model/declarations.go). A passing check of the second guest’s reply cannot fill a gap in the check of the first reservation. External tools execute procedures. A reviewer judges whether the checks suffice.
5. `specdoc.Generate` consumes the specification and assessment. Keep [report placement](internal/specdoc/plan.go) separate from [collection membership](internal/specdoc/directory.go). Render passages in source order and retain their original locations. Initialization and build share one rule for the root report path. `specdoc.Check` compares the delivered edition with the plan. `specdoc.Write` installs it after checking destinations. A source error blocks replacement of the last good edition.

### Shared formats and dependencies

- [The metamodel](model/metamodel.yaml) governs the interchange format and the allowed relationship endpoints. The [Markdown mapping profile](model/markdown-mapping.md) defines extraction. Follow [model maintenance](model/README.md) to regenerate the JSON Schema and range catalog.
- `internal/specfile` supplies frontmatter, Goldmark outlines, references, document-local identifiers, project discovery and the source cache. `internal/diagnostic` describes findings. The producer supplies each rule ID and message.
- The packages for systems, quality models, rules, jobs, use cases, concepts and requirements own their parsing, validation and templates. `internal/speccollection` supplies common collection lookup and listing. Add a built-in form to the registry and give it a starting page in [the handbook catalog](docs/cli-handbook/topics.json). The [format generator](scripts/generate/format.go) exercises the draft and reader for that form.
- Keep command dependencies in the adapter. Keep inspection independent of the registered kinds, assessment independent of presentation, and filesystem changes outside report planning. [The dependency test](internal/integration/architecture_test.go) checks production imports. The [reader exercise](docs/maintainers/reader-exercise.md) checks whether people can follow the decisions.

Test a new construct with valid, invalid and source-location examples. Preserve unknown prose, distinguish draft omissions from structural errors and leave the author’s source unchanged during inspection.

### Where to change a behavior

| Change | Owner and consumers | Independent check |
| --- | --- | --- |
| Reorder a system report | Move the section in `systemOutline` in `internal/specdoc/overview_layout.go`. Move Scope with its Out of scope subsection. The planner uses the outline to place passages, omit empty sections, allocate anchors and build navigation. Components have their own outline. | The To-do reader journey in `scripts/check-example/check.py` names the expected heading order, nesting and destinations. Change those expectations when the intended reading order changes. |
| Accept a section heading | `specfile.SectionSlot` in `internal/specfile/profile.go` owns the vocabulary. A heading introduces the slot it names in sentence case, so `Out of scope` introduces `out_of_scope`, when its class declares that slot and `sectionSlots` lists it as authored in Markdown. `irregularHeadings` names the titles that depart from the convention and `headingOwners` restricts titles to the classes that author them. Export maps a rich-text section through the same rule; give a structured section, such as a collection or a link-bearing field, its own arm in the kind's mapper in `internal/model`. | `internal/specfile/testdata/section-headings.tsv` pins every accepted class and heading. `TestCheckAndExportAcceptTheSameHeadings` in `internal/model` fails when check accepts a heading that export does not map. |
| Add an allowed relationship endpoint | Edit the slot’s `range` or `any_of` in `model/metamodel.yaml` and run `mise run model-generate`. Export and offline validation consume the generated ranges. If a core diagram shows that relationship, include the new endpoint in its node selection. | Use a named accepted target and a named wrong-kind target in an authored example. For scenario steps, see `TestIllustrationIsExplicitAndRejectsWrongEndpoint` and the To-do example’s check that a step illustrates the availability requirement. |
| Revise the invalid-slug message | `specfile.Layout.ValidateSlug` owns the collection slug grammar and repair text. `Layout.Create` and `Layout.LocalPath` apply it when a file is created or looked up by slug. Each type supplies its optional example through `SlugExample`. `specfile.ReadMember` reports a malformed collection filename as `layout.<kind>-name`. Named systems and components derive filenames from their headings through `NameSlug`. | `diagnostics.txtar` checks the literal text, stream and process status for invalid `new job` and `new feature` slugs and a malformed job filename. |
| Change a finding’s severity or diagnostic ID | Change the producer that detects the condition. `internal/check` aggregates located findings. `internal/cli` formats reports and maps failures to process status. Update the diagnostic reference when the public rule changes. | The process tests exercise complete scans with findings, incomplete scans and invalid invocations. |
| Change system grouping in a family list | `internal/speccollection` groups by system source path, sorts equally named systems by path, and puts unassociated members last. `speccollection.Members` gives `dotspec list <kind>` that order for every collection kind, and the CLI writes one list envelope for all of them. | The job store fixtures in `internal/job/store_test.go` include distinct systems with the same name, unassociated members and nested scopes. `internal/speccollection/collection_test.go` covers listing from a subtree. |

### Follow an authored link into a report

The **Illustrates** field in the To-do use case links a scenario step to the availability requirement. To follow that link through the CLI, start with the [authored step](examples/todo/specs/use-cases/work-through-list.use-case.spec.md#main-success-scenario).

1. `check.InspectSources` discovers the selected layouts, acquires the Markdown in a `specfile.SourceSet`, and runs the use-case inspector. The shared Markdown parser preserves source positions. The use-case parser interprets the scenario structure. The checker follows direct references within the repository and records the target file in its inventory.
2. `model.ExportInspection` takes that inventory, including the type registrations used during discovery. The mapper associates the link occurrence and its source span with the scenario step. Resolution identifies the target, and the generated slot contract determines whether the step may illustrate it. A saved snapshot carries the authored evidence for offline validation.
3. `model.NewSpecification` indexes the declared relationship. `specdoc.Generate` plans pages and fragment destinations from the specification and its verification assessment. `internal/specdoc/relationship_layout.go` supplies reader-facing labels and placement for each direction. `specdoc.Write` reconciles generated files, and `specdoc.Check` inspects the delivered Markdown, including its links and attribution.
4. The To-do example reads exported JSON and follows links in the built reports. Keep the expected target, heading order and source links in the example expressed in the project's own terms. Its acceptance procedure exercises the running app across a restart. [Example verification](scripts/check-example/check.py) · [App acceptance procedure](examples/todo/tests/acceptance.py).

When a context provider reads Markdown during inspection, pass the inspection’s source set through to the type reader. This keeps context checks and export on the same observed file revision. A new inspection acquires subsequent edits. Check records each source’s context resolution in `Inventory.Contexts`, and export maps those results rather than calling the provider again, so both apply one selection rule.

### Adding a specification type

Ask two questions before adding a specification type. **What product intent does this subject own? Why must an author maintain it independently?** An independently authored reference, such as a quality model, has its own document type and filename suffix. Reserve `*.spec.md` and `SpecificationType` for roots that meet both tests. [What belongs in a specification?](docs/cli-handbook/explanations/what-belongs-in-a-specification.md)

For example, a new concept action already has an editable home and an address within its concept. A new specification root needs a concrete specification class and a Markdown mapping that explains its declaration. Add its frontmatter value to `SpecificationType` in the metamodel. [Specification authority](docs/maintainers/plans/specification-authority.md#what-each-source-owns) · [Model maintenance](model/README.md#regeneration).

Define a `specfile.Layout` in the owning type package with its specification type
(the `Kind` field) and its suffix. For a collection such as jobs, provide the default collection directory. For a named directory owner, see the system and component declarations in `internal/specfile/subject.go`. Use that layout for discovery,
placement validation, creation, and direct lookup so those operations agree.
For a collection with user-supplied slugs, `Layout.Create` and `Layout.LocalPath` enforce the slug grammar from `Layout.ValidateSlug`. `Layout.Create` takes the working directory, checks the slug before it touches the filesystem, then resolves the directory, so a type's `Init` only chooses its template. Set `SlugExample` when the repair text should illustrate a valid name. Read each file through `specfile.ReadMember`, which reports a malformed filename as `layout.<kind>-name` at the file's path, then set the slug and path on the result.

Define a metadata struct embedding `specfile.Metadata` with `yaml:",inline"` and
pass a fresh pointer to `(*specfile.Markdown).TypedOutline`. The shared decoder rejects fields outside that schema. Interpret
sections in the type package; register any explicit IDs with `specfile.Identifiers`
before validating local references with `(*specfile.Outline).ValidateReferences`. Preserve authored Markdown and source locations.

Expose a `CheckType` integration supplying the layout and an
inspector that reads the file and returns writing advice only after structural
validation succeeds. `check.ReadType` builds the inspector and `References` from
the type's reader. Attach a context provider only when the type needs other
sources. Types built with `speccollection.CheckType`, and the product and
component types, attach `system.CheckContext`; other types need not
depend on system specifications. Providers report attempted source paths even
when reads fail, and the checker distinguishes structural findings from incomplete
scans. Sharing a provider instance resolves it once per owning directory. Its optional
`Inspect` function contributes findings from context files. A type can supply
`References` to expose validated identities and authored links, and
`InspectContext` to check relationships against those resolved sources after
context validation succeeds; requirements use this for attribute labels.

The checker follows one reference edge from selected specs and their system
context. Pass the supported target types to `check.Focused` so target parsers
can expose type-specific IDs. Targets contribute structural diagnostics and
context accounting, but do not recursively expand the scan.

Connect the kind to its class in `internal/specfile/profile.go` so its headings can be checked against the model. Register the checker in `All()` in `internal/speckinds/speckinds.go`; `check` uses it for project and focused checks. Add one entry to the kind table in `internal/cli/kinds.go` with the kind's domain description, `new` operand and flags, creator and lister; `dotspec new <kind>` and `dotspec list <kind>` are generated from it, and `TestKindTableContracts` covers the new entry. Map the parsed subject and its fields in `internal/model/mapping.go`; a guard test fails when a registered kind lacks a root class, a domain mapping or an authored suffix that matches its layout. Give its report a family directory in `families` in the document plan; the report's filename follows from the authored suffix and its type from the model's report class. Add its concrete class to the specification-type tests. [Document planning](internal/specdoc/plan.go) · [Specification-type checks](internal/model/specification_types_test.go).
`internal/check/testdata/quality` is a minimal integration fixture demonstrating
another type with its own metadata and no dependency on existing domain packages;
its deliberately different metadata is test-only. It is not a supported
specification type.

From the repository root, run `mise exec -- go test ./internal/check -run IndependentType` to exercise the fixture’s discovery, direct inspection and advice. For a public type, follow a real authored example from creation and inspection through snapshot export and the generated specification. Check that its source yields one primary record and that its report page leads back to it. Add its authoring topic and diagnostic destinations, exercise the public commands in the example gate, regenerate, and run the full check. [Snapshot export criteria](specs/requirements/model-source-fidelity.requirement.spec.md#criterion) · [Handbook publication](docs/maintainers/handbook.md#distribute-the-same-guides).

## CLI changes and generated artifacts

Follow [CLI design](docs/maintainers/cli-design.md). Declare commands, flags, and examples in
the Cobra tree. `scripts/generate` reads that tree without executing it for the
reference; its command output examples run real commands in a temporary project. Templates
come from the type packages. Edit those sources, then run `mise run generate`.

## Specification tests and implementation tests

Each product decision has one governing source. When a CLI example introduces required behavior, declare where that decision lives. The scripts in `internal/integration/testdata/*.txtar` own their example inputs, commands and expected observations. A subject can name a suite under `specifications` with its category and source. Other subjects can link to the same declaration or to a specific native definition. The [Command invocation concept](internal/integration/specs/concepts/cli-interaction.concept.spec.md) links additional scripts beside the sources they exercise.

Declare a test that assesses an existing promise under `verification`. For example, the [repeatable-inspection requirement](specs/quality/reliability/repeatability/repeatable-inspection.requirement.spec.md) names the corresponding function in `internal/cli/quality_contracts_test.go`. A verification result records a run against an identified revision and conditions. Implementation tests may change with private parser decisions or regressions while preserving the specified behavior.

`mise run spec-sources-check` runs `scripts/check-spec-sources`, a repository-owned
consumer of `dotspec sources --json`. The inventory includes named sources and procedures as
well as links in the body, so the script sees tests listed either way. It selects
the two sets above, requires a successful complete inventory, and fails with the
missing paths. The same task runs in `mise run check` locally and in CI. The script
checks file coverage, not assertion adequacy or whether a declared role or a link's
prose correctly describes the test. Adapt its selection rules in other projects;
dotspec has no built-in test-file policy.

Tests in `internal/integration/testdata/*.txtar` describe real subprocess workflows
and their files together. `status CODE COMMAND ...` asserts the exact process exit
code; `stdout`, `stderr`, and `cmp` verify results. Add scenarios there for changes
to path handling, pipelines, command composition, or error behavior. Keep parser
edge cases in package-local Go tests and seed relevant cases into the fuzz targets.

The command-example test executes examples declared on the Cobra tree. When the README quick start changes, try it in a new directory with the rebuilt binary on PATH and open the system report named in the build output.

The bundled ISO/IEC 25010:2023 model is authored Markdown under
`internal/qualitymodel/specs/quality-models/`. The CLI embeds that file and
publishes it offline as `dotspec docs quality-models/iso-25010-2023`. Edit
definitions in the source file, retain attribution, and run `mise run generate`. The `internal/qualitymodel/apply` package relocates Markdown references while copying definitions into system attribute files. Try a selective copy in a disposable project and inspect its source attribution. [Apply selected attributes](docs/cli-handbook/specifications/system-quality-attributes.md#define-a-quality-attribute).

Keep the bundled model's prompts original rather than importing quotations from
the standard. Bundle another model only when it is MIT-compatible and a worked
example or governing specification uses it.

## Verify the runnable example

Run `mise run example-check` from the repository root. The same read-only task
runs in CI through `mise run check`. It builds the CLI, checks coverage of public
commands and model fields, tests the app across restart and rejects deliberately
broken temporary copies. See the [To-do walkthrough](examples/todo/README.md).

## Push to main

Enable the tracked hook once per clone with `git config --local core.hooksPath .githooks`. If you already have custom hooks, keep their directory and add `mise run pre-push` to the existing pre-push hook, propagating failures. Git needs mise on PATH.

Update your local main with `git pull --ff-only`, commit your changes, then run `git push origin main`. The hook checks formatting, runs `go test ./...`, validates the specifications, and detects generated documentation drift. You can run the same checks before committing with `mise run pre-push`.

GitHub accepts ordinary fast-forward pushes and protects main against force pushes and deletion. Follow the push in Actions. A successful Ubuntu run uploads `main-ci.json` in the `main-ci` artifact, identifying the run and commit eligible for release. If CI fails, fix forward and push again. Website changes also trigger the path-filtered Mintlify and quickstart checks.
