# CLI reference

Run project commands in the directory containing your specifications. Substitute your own names and paths in the examples. The root command's flags, including `-C`, apply to every command. Handbook reading commands work from any directory.

## dotspec

Specify what software must do and why, alongside its code

```sh
dotspec [flags]
```

Write Markdown specifications alongside your code, check their sources and build a linked specification for review.

Kinds: run dotspec new --help. Handbook: run dotspec docs.

Exit codes: 0 success (advice is nonfatal), 1 specification findings, 2 invalid invocation or operational failure.

```sh
dotspec init "Booking desk"
dotspec new requirement avoid-double-booking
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

Publish under specification/ beside dotspec.yaml and print the root system report or, for a catalog, its index. Source errors prevent all writes. Exits 1 when error findings are reported.

Learn more: dotspec docs docs/reference/inspection.md#check-the-generated-requirements-specification

```sh
dotspec build
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for build |

## dotspec check

Check a project, directory or specification file

```sh
dotspec check [<path>] [flags]
```

Check authored specifications and the reference documents they cite, using the same discovery rules as list. With no `<path>`, check covers the enclosing project; a directory narrows it to that subtree, and a specification file checks that file and the context it requests. A project declaring systems must have one local root. A whole-project check also checks that the generated specification is current, unless build.enabled is false. With --all, check covers every project discovered in the workspace separately and exits with the highest project exit code.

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

Generate the autocompletion script for the specified shell

```sh
dotspec completion [flags]
```

Generate the autocompletion script for dotspec for the specified shell.
See each sub-command's help for details on how to use the generated script.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for completion |

## dotspec completion bash

Generate the autocompletion script for bash

```sh
dotspec completion bash
```

This script depends on the 'bash-completion' package.
If it is not installed already, you can install it via your OS's package manager.

To load completions in your current shell session:

```bash
source <(dotspec completion bash)
```

To load completions for every new session, execute once:

#### Linux:

```bash
dotspec completion bash > /etc/bash_completion.d/dotspec
```

#### macOS:

```bash
dotspec completion bash > $(brew --prefix)/etc/bash_completion.d/dotspec
```

You will need to start a new shell for this setup to take effect.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for bash |
| `--no-descriptions` | `false` | disable completion descriptions |

## dotspec completion fish

Generate the autocompletion script for fish

```sh
dotspec completion fish [flags]
```

To load completions in your current shell session:

```fish
dotspec completion fish | source
```

To load completions for every new session, execute once:

```fish
dotspec completion fish > ~/.config/fish/completions/dotspec.fish
```

You will need to start a new shell for this setup to take effect.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for fish |
| `--no-descriptions` | `false` | disable completion descriptions |

## dotspec completion powershell

Generate the autocompletion script for powershell

```sh
dotspec completion powershell [flags]
```

To load completions in your current shell session:

```powershell
dotspec completion powershell | Out-String | Invoke-Expression
```

To load completions for every new session, add the output of the above command
to your powershell profile.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for powershell |
| `--no-descriptions` | `false` | disable completion descriptions |

## dotspec completion zsh

Generate the autocompletion script for zsh

```sh
dotspec completion zsh [flags]
```

If shell completion is not already enabled in your environment you will need
to enable it.  You can execute the following once:

```zsh
echo "autoload -U compinit; compinit" >> ~/.zshrc
```

To load completions in your current shell session:

```zsh
source <(dotspec completion zsh)
```

To load completions for every new session, execute once:

#### Linux:

```zsh
dotspec completion zsh > "${fpath[1]}/_dotspec"
```

#### macOS:

```zsh
dotspec completion zsh > $(brew --prefix)/share/zsh/site-functions/_dotspec
```

You will need to start a new shell for this setup to take effect.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for zsh |
| `--no-descriptions` | `false` | disable completion descriptions |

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

Help provides help for any command in the application.
Simply type dotspec help [path to command] for full details.

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for help |

## dotspec init

Start a specification project

```sh
dotspec init <system-name> [flags]
```

Write dotspec.yaml and a root system draft in the working directory. The system name sets the heading and determines the filename and default project name. If the manifest exists or the project would include an existing system, dotspec exits 2 and writes nothing. A new project inside another project stops the parent from scanning this directory.

By default, create or append guidance in AGENTS.md so future contributors can find the specification. Review and edit it freely. Later builds leave it alone.

Learn more: dotspec docs adoption

```sh
dotspec init "Booking desk"
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for init |
| `--json` | `false` | emit the result as JSON |
| `--name <project>` | `` | write `<project>` to dotspec.yaml instead of the system name's slug |
| `--no-agent-instructions` | `false` | skip AGENTS.md when the project has its own guidance policy |

## dotspec list

List the specifications of one kind

```sh
dotspec list <kind> [flags]
```

List files of one kind in the enclosing project. Systems and components follow explicit Part of links. Other kinds are grouped by system when applicable.

Run dotspec docs `<kind>` for authoring guidance.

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

Learn more: dotspec docs concept

```sh
dotspec list concept
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for concept |
| `--json` | `false` | emit the result as JSON |

## dotspec list domain

List project domains

```sh
dotspec list domain [flags]
```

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

Learn more: dotspec docs rule

```sh
dotspec list rule
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for rule |
| `--json` | `false` | emit the result as JSON |

## dotspec list system

List systems by Part of

```sh
dotspec list system [flags]
```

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

Learn more: dotspec docs use-case

```sh
dotspec list use-case
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for use-case |
| `--json` | `false` | emit the result as JSON |

## dotspec new

Create a specification draft

```sh
dotspec new <kind> [flags]
```

Create a draft under the working directory. Quality attributes belong to its governing system. If the target already exists, dotspec exits 2 and leaves it unchanged.

Run dotspec docs `<kind>` for authoring guidance.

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

Describe a part of a system and its responsibilities

```sh
dotspec new component <name> [flags]
```

Use --part-of to specify the parent system or component explicitly. The heading and filename come from `<name>.`

Learn more: dotspec docs component

```sh
dotspec new component Intake -C internal --part-of ../specs/new-system.system.spec.md
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for component |
| `--json` | `false` | emit the result as JSON |
| `--part-of <path>` | `` | required parent system or component source `<path>` relative to the working directory |

## dotspec new concept

Describe purposeful product behavior through state and actions

```sh
dotspec new concept <slug> [flags]
```

Writes `specs/concepts/<slug>.concept.spec.md` below the working directory.

Learn more: dotspec docs concept

```sh
dotspec new concept job-map
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for concept |
| `--json` | `false` | emit the result as JSON |

## dotspec new domain

Define an area of business activity

```sh
dotspec new domain <slug> [flags]
```

Writes `specs/domains/<slug>.domain.spec.md` below the working directory.

Learn more: dotspec docs domain

```sh
dotspec new domain daily-planning
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for domain |
| `--json` | `false` | emit the result as JSON |

## dotspec new feature

Describe what a feature enables and why it matters

```sh
dotspec new feature <slug> [flags]
```

Writes `specs/features/<slug>.feature.spec.md` below the working directory.

Learn more: dotspec docs feature

```sh
dotspec new feature task-search
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for feature |
| `--json` | `false` | emit the result as JSON |

## dotspec new job

Define jobs to be done (JTBDs)

```sh
dotspec new job <slug> [flags]
```

Writes `specs/jobs/<slug>.job.spec.md` below the working directory.

Learn more: dotspec docs job

```sh
dotspec new job develop-requirements
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for job |
| `--json` | `false` | emit the result as JSON |

## dotspec new quality-attribute

Adopt a quality attribute for a system, blank or from a quality model

```sh
dotspec new quality-attribute <id>... [flags]
```

Create a definition in `specs/quality/<id>/` for each ID in the system that governs the working directory. Without --from, start with a blank definition. With --from, copy and cite the selected terms, add missing parents and reuse existing ones. Preview the decisions and file contents with --dry-run.

Learn more: dotspec docs quality-attribute

```sh
dotspec new quality-attribute recoverability --from iso-25010-2023 --dry-run
```

| Flag | Default | Description |
| --- | --- | --- |
| `--dry-run` | `false` | preview the decisions and new file contents without writing |
| `--from <model>` | `` | copy from a bundled or local `<model>` by slug or a local model by path |
| `-h, --help` | `false` | help for quality-attribute |
| `--json` | `false` | emit the result as JSON |

## dotspec new quality-model

Define reusable quality attributes for systems to adopt

```sh
dotspec new quality-model <slug> [flags]
```

Writes `specs/quality-models/<slug>.quality-model.md` below the working directory.

Learn more: dotspec docs quality-model

```sh
dotspec new quality-model organization-quality
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for quality-model |
| `--json` | `false` | emit the result as JSON |

## dotspec new requirement

Specify required results, rules, properties, and restrictions

```sh
dotspec new requirement <slug> [flags]
```

Writes `specs/requirements/<slug>.requirement.spec.md` below the working directory.

Learn more: dotspec docs requirement

```sh
dotspec new requirement reject-existing-target
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for requirement |
| `--json` | `false` | emit the result as JSON |

## dotspec new rule

State what governs a decision independently of its enforcement

```sh
dotspec new rule <slug> [flags]
```

Writes `specs/rules/<slug>.rule.spec.md` below the working directory.

Learn more: dotspec docs rule

```sh
dotspec new rule purchase-approval
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for rule |
| `--json` | `false` | emit the result as JSON |

## dotspec new system

Describe a system's purpose, scope, and context

```sh
dotspec new system <name> [flags]
```

Create a subsystem under the system named by --part-of. The heading and filename come from `<name>.` Use dotspec init for the root system.

Learn more: dotspec docs system

```sh
dotspec new system Billing -C internal --part-of ../specs/new-system.system.spec.md
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for system |
| `--json` | `false` | emit the result as JSON |
| `--part-of <path>` | `` | required parent system source `<path>` relative to the working directory |

## dotspec new use-case

Describe actor goals and interactions with a system

```sh
dotspec new use-case <slug> [flags]
```

Writes `specs/use-cases/<slug>.use-case.spec.md` below the working directory.

Learn more: dotspec docs use-case

```sh
dotspec new use-case check-specifications
```

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for use-case |
| `--json` | `false` | emit the result as JSON |

## dotspec snapshot

Export and validate specification snapshots

```sh
dotspec snapshot [flags]
```

Export a project's source text, named domain fields, located relationships and inspection findings as one versioned JSON snapshot, print the snapshot's JSON Schema, or validate a saved snapshot.

Learn more: dotspec docs guides/export-snapshots

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for snapshot |

## dotspec snapshot export

Export a source-backed specification snapshot as JSON

```sh
dotspec snapshot export [<dir>] [flags]
```

Export selected specifications, reusable quality models, enclosing systems, and direct reference context as JSON. Retain readable Markdown and source locations, including diagnostics for invalid documents. Omit `<dir>` for the enclosing project or pass a directory to select a subtree. Discovery and authoring findings follow check. External references are never fetched. Exits 1 when error findings are reported.

Learn more: dotspec docs guides/export-snapshots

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

Learn more: dotspec docs guides/export-snapshots

| Flag | Default | Description |
| --- | --- | --- |
| `-h, --help` | `false` | help for validate |
| `--json` | `false` | emit the result as JSON |

## dotspec sources

Find source files and the references that reach them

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

