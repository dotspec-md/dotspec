# CLI reference

Run project commands in the directory containing your specifications. Substitute your own names and paths in the examples. The root command's flags, including `-C`, apply to every command. Handbook reading commands work from any directory.

## dotspec

Specify what software must do and why, alongside its code

```sh
dotspec [flags]
```

Specify what software must do and why, alongside its code: author Markdown specifications, check them and the artifacts that carry their intent, and build one generated specification a reader can navigate.

Kinds: run dotspec new --help. Handbook: run dotspec docs.

Exit codes: 0 success (advice is nonfatal), 1 specification findings, 2 invalid invocation or operational failure.

```sh
dotspec init "Booking desk"
dotspec new requirement fast-save
dotspec build
dotspec check
```

| Flag | Default | Description |
| --- | --- | --- |
| `-C, --chdir <dir>` | `` | run as if dotspec was started in `<dir>` |
| `-h, --help` | `false` | help for dotspec |
| `-v, --version` | `false` | version for dotspec |

## dotspec build

Build the generated specification

```sh
dotspec build [flags]
```

Generate the enclosing project's report under specification/ and print its entry point. By default, update the specification link in the project's agent instructions. Set build.agent_instruction_files to [] in dotspec.yaml to opt out. Source errors prevent all writes. Exits 1 when error findings are reported.

Learn more: dotspec docs docs/reference/inspection.md#check-the-generated-requirements-specification

```sh
dotspec build
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for build |

## dotspec check

Check specifications and reference documents in a project subtree

```sh
dotspec check [<path>] [flags]
```

Check authored specifications and the reference documents they cite, using the same discovery rules as list. With no `<path>`, check covers the enclosing project; a directory narrows it to that subtree, and a specification file checks that file and the context it requests. A whole-project check in a project declared with dotspec.yaml also checks that the generated specification is current, unless build.enabled is false. With --all, check covers every project discovered in the workspace separately and exits with the highest project exit code.

A passing check means no checked file has an error finding from dotspec's automated checks. Exits 1 when error findings are reported.

Learn more: dotspec docs docs/reference/inspection.md#check-specifications

```sh
dotspec check
dotspec check internal --json
```

| Flag | Default | Description |
| --- | --- | --- |
| `--all` | `false` | check every discovered project separately |
| `-h, --help` | `false` | help for check |
| `--json` | `false` | emit the result as JSON |

## dotspec completion

Generate a shell completion script

```sh
dotspec completion [flags]
```

Generate a completion script, then load it using your shell's completion setup.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for completion |

## dotspec completion bash

Generate the bash completion script

```sh
dotspec completion bash [flags]
```

```sh
dotspec completion bash
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for bash |
| `--no-descriptions` | `false` | omit completion descriptions |

## dotspec completion fish

Generate the fish completion script

```sh
dotspec completion fish [flags]
```

```sh
dotspec completion fish
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for fish |
| `--no-descriptions` | `false` | omit completion descriptions |

## dotspec completion powershell

Generate the powershell completion script

```sh
dotspec completion powershell [flags]
```

```sh
dotspec completion powershell
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for powershell |
| `--no-descriptions` | `false` | omit completion descriptions |

## dotspec completion zsh

Generate the zsh completion script

```sh
dotspec completion zsh [flags]
```

```sh
dotspec completion zsh
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for zsh |
| `--no-descriptions` | `false` | omit completion descriptions |

## dotspec docs

Browse the offline authoring handbook

```sh
dotspec docs [<topic> | <page>[#<section>] | <diagnostic-id> | <words>...] [flags]
```

Browse topics, open a page or section, or search this version's handbook and bundled examples. Topic names and exact addresses open directly. Enter words to find matching pages.

```sh
dotspec docs
dotspec docs job
dotspec docs success criteria
dotspec docs specifications/jobs-to-be-done
dotspec docs job.performer
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for docs |

## dotspec help

Help about any command

```sh
dotspec help [command] [flags]
```

Show the help for any command, such as dotspec help check.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for help |

## dotspec init

Start a specification project

```sh
dotspec init <system-name> [flags]
```

Start a specification project in the working directory. Init writes dotspec.yaml, which declares the project, and the root system specification, whose heading is `<system-name>` and whose filename is derived from it. The project name defaults to the system name's slug. Init refuses to overwrite either file and exits 2 instead. When the directory lies inside another project, init says so: that project's discovery now stops at the new manifest.

Learn more: dotspec docs system

```sh
dotspec init Bookings
dotspec init --example booking-desk
```

| Flag | Default | Description |
| --- | --- | --- |
| `--example` | `false` | build the named worked example in a new subdirectory (booking-desk) |
| `-h, --help` | `false` | help for init |
| `--json` | `false` | emit the result as JSON |
| `--name <project>` | `` | project name written to dotspec.yaml; defaults to the system name's slug |

## dotspec list

List the specifications of one kind

```sh
dotspec list <kind> [flags]
```

List the specification files of one kind in the enclosing project, grouped by the system each belongs to. list system prints systems by directory, and list component prints components by their Part of links.

### Context

- [`dotspec list system`](#dotspec-list-system) — Describe a system's purpose, scope, and context. See `dotspec docs system`.
- [`dotspec list domain`](#dotspec-list-domain) — Define an area of business activity. See `dotspec docs domain`.
- [`dotspec list job`](#dotspec-list-job) — Define jobs to be done (JTBDs). See `dotspec docs job`.
- [`dotspec list rule`](#dotspec-list-rule) — State what governs a decision independently of its enforcement. See `dotspec docs rule`.

### Functionality

- [`dotspec list feature`](#dotspec-list-feature) — Describe what a feature enables and why it matters. See `dotspec docs feature`.
- [`dotspec list use-case`](#dotspec-list-use-case) — Describe actor goals and interactions with a system. See `dotspec docs use-case`.

### Requirements

- [`dotspec list requirement`](#dotspec-list-requirement) — Specify required results, rules, properties, and restrictions. See `dotspec docs requirement`.
- [`dotspec list quality-attribute`](#dotspec-list-quality-attribute) — Adopt a quality attribute for a system, blank or from a quality model. See `dotspec docs quality-attribute`.
- [`dotspec list quality-model`](#dotspec-list-quality-model) — Define reusable quality attributes for systems to adopt. See `dotspec docs quality-model`.

### Design

- [`dotspec list concept`](#dotspec-list-concept) — Describe purposeful product behavior through state and actions. See `dotspec docs concept`.
- [`dotspec list component`](#dotspec-list-component) — Describe a part of a system and its responsibilities. See `dotspec docs component`.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for list |

## dotspec list component

List components by Part of

```sh
dotspec list component [flags]
```

List components by Part of. Describe a part of a system and its responsibilities.

Learn more: dotspec docs component

```sh
dotspec list component
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for component |
| `--json` | `false` | emit the result as JSON |

## dotspec list concept

List concepts by system

```sh
dotspec list concept [flags]
```

List concepts by system. Describe purposeful product behavior through state and actions.

Learn more: dotspec docs concept

```sh
dotspec list concept
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for concept |
| `--json` | `false` | emit the result as JSON |

## dotspec list domain

List domains by system

```sh
dotspec list domain [flags]
```

List domains by system. Define an area of business activity.

Learn more: dotspec docs domain

```sh
dotspec list domain
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for domain |
| `--json` | `false` | emit the result as JSON |

## dotspec list feature

List features by system

```sh
dotspec list feature [flags]
```

List features by system. Describe what a feature enables and why it matters.

Learn more: dotspec docs feature

```sh
dotspec list feature
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for feature |
| `--json` | `false` | emit the result as JSON |

## dotspec list job

List jobs by system

```sh
dotspec list job [flags]
```

List jobs by system. Define jobs to be done (JTBDs).

Learn more: dotspec docs job

```sh
dotspec list job
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for job |
| `--json` | `false` | emit the result as JSON |

## dotspec list quality-attribute

List quality attributes by system

```sh
dotspec list quality-attribute [flags]
```

List quality attributes by system. Adopt a quality attribute for a system, blank or from a quality model.

Learn more: dotspec docs quality-attribute

```sh
dotspec list quality-attribute
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for quality-attribute |
| `--json` | `false` | emit the result as JSON |

## dotspec list quality-model

List quality models by system

```sh
dotspec list quality-model [flags]
```

List quality models by system. Define reusable quality attributes for systems to adopt.

Learn more: dotspec docs quality-model

```sh
dotspec list quality-model
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for quality-model |
| `--json` | `false` | emit the result as JSON |

## dotspec list requirement

List requirements by system

```sh
dotspec list requirement [flags]
```

List requirements by system. Specify required results, rules, properties, and restrictions.

Learn more: dotspec docs requirement

```sh
dotspec list requirement
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for requirement |
| `--json` | `false` | emit the result as JSON |

## dotspec list rule

List rules by system

```sh
dotspec list rule [flags]
```

List rules by system. State what governs a decision independently of its enforcement.

Learn more: dotspec docs rule

```sh
dotspec list rule
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for rule |
| `--json` | `false` | emit the result as JSON |

## dotspec list system

List systems by directory

```sh
dotspec list system [flags]
```

List systems by directory. Describe a system's purpose, scope, and context.

Learn more: dotspec docs system

```sh
dotspec list system
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for system |
| `--json` | `false` | emit the result as JSON |

## dotspec list use-case

List use cases by system

```sh
dotspec list use-case [flags]
```

List use cases by system. Describe actor goals and interactions with a system.

Learn more: dotspec docs use-case

```sh
dotspec list use-case
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for use-case |
| `--json` | `false` | emit the result as JSON |

## dotspec new

Create a specification draft of one kind

```sh
dotspec new <kind> [flags]
```

Create a specification draft of one kind below the working directory and report its path with the authoring guide to read next. New never overwrites: when the target already exists, it changes nothing and exits 2.

### Context

- [`dotspec new system`](#dotspec-new-system) — Describe a system's purpose, scope, and context. See `dotspec docs system`.
- [`dotspec new domain`](#dotspec-new-domain) — Define an area of business activity. See `dotspec docs domain`.
- [`dotspec new job`](#dotspec-new-job) — Define jobs to be done (JTBDs). See `dotspec docs job`.
- [`dotspec new rule`](#dotspec-new-rule) — State what governs a decision independently of its enforcement. See `dotspec docs rule`.

### Functionality

- [`dotspec new feature`](#dotspec-new-feature) — Describe what a feature enables and why it matters. See `dotspec docs feature`.
- [`dotspec new use-case`](#dotspec-new-use-case) — Describe actor goals and interactions with a system. See `dotspec docs use-case`.

### Requirements

- [`dotspec new requirement`](#dotspec-new-requirement) — Specify required results, rules, properties, and restrictions. See `dotspec docs requirement`.
- [`dotspec new quality-attribute`](#dotspec-new-quality-attribute) — Adopt a quality attribute for a system, blank or from a quality model. See `dotspec docs quality-attribute`.
- [`dotspec new quality-model`](#dotspec-new-quality-model) — Define reusable quality attributes for systems to adopt. See `dotspec docs quality-model`.

### Design

- [`dotspec new concept`](#dotspec-new-concept) — Describe purposeful product behavior through state and actions. See `dotspec docs concept`.
- [`dotspec new component`](#dotspec-new-component) — Describe a part of a system and its responsibilities. See `dotspec docs component`.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for new |

## dotspec new component

Create a component specification

```sh
dotspec new component <name> [flags]
```

Describe a part of a system and its responsibilities. The `<name>` becomes the heading, and the filename is derived from it. --part-of names the parent system or component, relative to the working directory; Part of is never inferred from the file's location.

Learn more: dotspec docs component

```sh
dotspec new component Intake -C internal --part-of ../specs/new-system.system.spec.md
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for component |
| `--json` | `false` | emit the result as JSON |
| `--part-of <path>` | `` | parent system or component source file, relative to the working directory |

## dotspec new concept

Create a concept specification

```sh
dotspec new concept <slug> [flags]
```

Describe purposeful product behavior through state and actions. Writes `specs/concepts/<slug>.concept.spec.md` below the working directory.

Learn more: dotspec docs concept

```sh
dotspec new concept job-map
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for concept |
| `--json` | `false` | emit the result as JSON |

## dotspec new domain

Create a domain specification

```sh
dotspec new domain <slug> [flags]
```

Define an area of business activity. Writes `specs/domains/<slug>.domain.spec.md` below the working directory.

Learn more: dotspec docs domain

```sh
dotspec new domain daily-planning
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for domain |
| `--json` | `false` | emit the result as JSON |

## dotspec new feature

Create a feature specification

```sh
dotspec new feature <slug> [flags]
```

Describe what a feature enables and why it matters. Writes `specs/features/<slug>.feature.spec.md` below the working directory.

Learn more: dotspec docs feature

```sh
dotspec new feature task-search
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for feature |
| `--json` | `false` | emit the result as JSON |

## dotspec new job

Create a job specification

```sh
dotspec new job <slug> [flags]
```

Define jobs to be done (JTBDs). Writes `specs/jobs/<slug>.job.spec.md` below the working directory.

Learn more: dotspec docs job

```sh
dotspec new job develop-requirements
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for job |
| `--json` | `false` | emit the result as JSON |

## dotspec new quality-attribute

Create a quality-attribute specification

```sh
dotspec new quality-attribute <id>... [flags]
```

Adopt a quality attribute for a system, blank or from a quality model. Each `<id>` becomes the attribute's ID and slug in the nearest enclosing system. Without --from, each attribute starts with a blank definition in `specs/quality/<id>/.` With --from, the definition is copied from the model's term and cited, and the term's missing parents are adopted too; parents the system already declares are reused. --dry-run previews the decisions and new file contents without writing.

Learn more: dotspec docs quality-attribute

```sh
dotspec new quality-attribute recoverability --from iso-25010-2023 --dry-run
```

| Flag | Default | Description |
| --- | --- | --- |
| `--dry-run` | `false` | preview the decisions and new file contents without writing |
| `--from <model>` | `` | copy from a bundled model, local model slug, or model source path |
| `-h, --help` | `false` | help for quality-attribute |
| `--json` | `false` | emit the result as JSON |

## dotspec new quality-model

Create a quality-model specification

```sh
dotspec new quality-model <slug> [flags]
```

Define reusable quality attributes for systems to adopt. With --from, the new model starts as a copy of a bundled model.

Learn more: dotspec docs quality-model

```sh
dotspec new quality-model organization-quality
dotspec new quality-model team-quality --from iso-25010-2023
```

| Flag | Default | Description |
| --- | --- | --- |
| `--from <model>` | `` | start from a copy of this bundled model |
| `-h, --help` | `false` | help for quality-model |
| `--json` | `false` | emit the result as JSON |

## dotspec new requirement

Create a requirement specification

```sh
dotspec new requirement <slug> [flags]
```

Specify required results, rules, properties, and restrictions. Writes `specs/requirements/<slug>.requirement.spec.md` below the working directory.

Learn more: dotspec docs requirement

```sh
dotspec new requirement reject-existing-target
```

| Flag | Default | Description |
| --- | --- | --- |
| `--attribute <id>` | `` | classify the requirement by this quality attribute of its governing system |
| `-h, --help` | `false` | help for requirement |
| `--json` | `false` | emit the result as JSON |

## dotspec new rule

Create a rule specification

```sh
dotspec new rule <slug> [flags]
```

State what governs a decision independently of its enforcement. Writes `specs/rules/<slug>.rule.spec.md` below the working directory.

Learn more: dotspec docs rule

```sh
dotspec new rule purchase-approval
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for rule |
| `--json` | `false` | emit the result as JSON |

## dotspec new system

Create a system specification

```sh
dotspec new system <name> [flags]
```

Describe a system's purpose, scope, and context. The `<name>` becomes the heading, and the filename is derived from it. --part-of names the parent system, relative to the working directory; a project's root system comes from dotspec init.

Learn more: dotspec docs system

```sh
dotspec new system Billing -C internal --part-of ../specs/new-system.system.spec.md
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for system |
| `--json` | `false` | emit the result as JSON |
| `--part-of <path>` | `` | parent system source file, relative to the working directory |

## dotspec new use-case

Create a use-case specification

```sh
dotspec new use-case <slug> [flags]
```

Describe actor goals and interactions with a system. Writes `specs/use-cases/<slug>.use-case.spec.md` below the working directory.

Learn more: dotspec docs use-case

```sh
dotspec new use-case check-specifications
dotspec new use-case review-change --template expanded
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for use-case |
| `--json` | `false` | emit the result as JSON |
| `--template brief\|expanded` | `brief` | writing prompts: brief or expanded (same document format) |

## dotspec snapshot

Export and validate specification snapshots

```sh
dotspec snapshot [flags]
```

Export a project's source text, named domain fields, located relationships and inspection findings as one versioned JSON snapshot, print the snapshot's JSON Schema, or validate a saved snapshot.

Learn more: dotspec docs specs/use-cases/export-specification-model.use-case.spec.md

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for snapshot |

## dotspec snapshot export

Export a source-backed specification snapshot as JSON

```sh
dotspec snapshot export [<path>] [flags]
```

Export selected specifications, reusable quality models, enclosing systems, and direct reference context as JSON. Retain readable Markdown and source locations, including diagnostics for invalid documents. With no `<path>`, export covers the enclosing project; a directory selects that subtree. Filesystem discovery and authoring findings follow check; external references are not fetched. Exits 1 when error findings are reported.

Learn more: dotspec docs specs/use-cases/export-specification-model.use-case.spec.md

```sh
dotspec snapshot export
dotspec snapshot export internal
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for export |

## dotspec snapshot schema

Print the embedded snapshot JSON Schema

```sh
dotspec snapshot schema [flags]
```

```sh
dotspec snapshot schema
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for schema |

## dotspec snapshot validate

Check a snapshot's shape, source ranges, and relationships

```sh
dotspec snapshot validate <file>|- [flags]
```

Validate a saved snapshot file, or - to read the snapshot from standard input. Source paths and external targets are not fetched.

A valid snapshot conforms to its declared model and mapping profile, and its source ranges and relationships are consistent; authoring errors it records faithfully do not make it invalid. Exits 1 when the snapshot is invalid.

Learn more: dotspec docs specs/use-cases/export-specification-model.use-case.spec.md

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for validate |
| `--json` | `false` | emit the result as JSON |

## dotspec sources

List specifications, verification procedures, reference documents, system context, and referenced files

```sh
dotspec sources [<path>] [flags]
```

List the files check reads: specifications, reference documents, enclosing system context and directly referenced files, each with the references that reach it. A named specification source shows what it defines. A verification procedure identifies the specification it assesses. With no `<path>`, sources covers the enclosing project; a directory narrows it to that subtree. A file selects its incoming references from the project inventory.

A listed reference means its target exists and can be addressed, not that the target is authoritative. Exits 1 when error findings are reported.

Learn more: dotspec docs docs/reference/inspection.md#discover-specification-sources

```sh
dotspec sources
dotspec sources internal --json
dotspec sources tests/acceptance.py
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for sources |
| `--json` | `false` | emit the result as JSON |

## dotspec upgrade

Update the standalone CLI or show how to update this installation

```sh
dotspec upgrade [flags]
```

Update the standalone CLI and embedded handbook to the release offered by the public installers. The upgrade verifies the signed checksums and keeps your project and PATH unchanged.

Use --dry-run to check the running copy without downloading a binary. For package-managed installations, the preview shows how to update through the original package manager.

Learn more: dotspec docs operations

```sh
dotspec upgrade --dry-run
```

| Flag | Default | Description |
| --- | --- | --- |
| `--dry-run` | `false` | preview the upgrade or show installation guidance without writing files |
| `-h, --help` | `false` | help for upgrade |
| `--json` | `false` | emit the result as JSON |

