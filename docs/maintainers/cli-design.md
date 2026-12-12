# CLI design

A contributor running a check in a terminal and a build saving its JSON report both need the findings, even when a specification fails. The report goes to standard output so either caller can keep it. The exit status lets the build decide whether to continue. This applies the distinction between primary output and messages in the *Command Line Interface Guidelines* and quality.md’s CLI guide. For a dotspec check, the findings themselves are the requested output. [Command Line Interface Guidelines, “The basics”](https://clig.dev/#the-basics) · [quality.md, “The basics”](https://github.com/qualitymd/quality.md/blob/6291df0e3173bf281f10a2a446a50eed041b7d21/docs/guides/cli-design.md#the-basics) · [Command invocation](../../internal/integration/specs/concepts/cli-interaction.concept.spec.md#observe-the-result).

## Commands and input

Start with the result the caller needs and the specification that governs the operation.
Consider what the caller learns from an empty result or a failure. Declare the
arguments, flags, short description and a worked invocation in Cobra under
`internal/cli`. Supply the files that invocation needs in the
[command example test](../../internal/cli/contracts_test.go).

- Write `<name>` for a required operand, `[<name>]` for an optional one and `...` for repetition. Use lowercase.
- Write flag help as a lowercase phrase with no closing period. In a string flag's help, enclose the placeholder in backticks. Both Cobra and the reference generator use pflag's `UnquoteUsage` to display it.
- Validate a group's arguments with `subcommands` and a leaf's with `operands` in [usage.go](../../internal/cli/usage.go). A misspelled subcommand should suggest the nearest match and exit `2`, including when followed by `--help`. A missing operand should name the placeholder from the usage line.
- Write examples without indentation. The command tree indents them for help.

Write a Long description in one shape: what the command does in domain terms; for `check`, `sources` and snapshot validation, one sentence on what the result establishes; and a closing `Learn more: dotspec docs <address>` line whose address opens a handbook topic or page. State the exit-code policy only in root help. On a leaf that can exit `1`, say so in one sentence.

Keep the grammar verb-first. The verbs are the same for every kind, so `new` and
`list` take the kind as a subcommand, as in `dotspec new requirement fast-save` and
`dotspec list use-case`, the way `kubectl create <type>` does. Both are generated
from the [kind registry](../../internal/speckinds/speckinds.go). Each entry supplies
the inspection type and its layout, frontmatter fields, description, plural,
draft writer and listing policy. The handbook generator reads this registry
and the starting pages in [topics.json](../cli-handbook/topics.json).
[Command setup](../../internal/cli/kinds.go) groups the kinds for both verbs.
The group help lists each kind once and explains how to open its handbook topic.
A missing kind points to that help.

System and component drafts require a `<name>` for the heading and a
`--part-of <path>` for the parent. Quality attributes take one or more IDs.
Only that command offers `--from` to adopt model definitions and `--dry-run` to
preview changes. Other drafts take a `<slug>`.

Every `list <kind> --json` result starts with `schema_version`, followed by `entries`
with `kind`, `slug`, `name`, absolute `path` and nullable `system`.

Root help groups the commands as Author (`init`, `new`), Inspect (`check`, `list`,
`sources`), Publish (`build`, `snapshot`), Install (`upgrade`) and Help (`docs`, `help`, `completion`).
A command ships only when a use case, requirement or concept in `specs/` governs it.
Project-wide `check` and `sources` are direct operations over the enclosing project.
The project lifecycle sits at the root too: `init` starts a project in the working
directory, and `build` writes its generated specification. Call that artifact the
*generated specification* in help, messages and docs; *report* names check reports
and the per-subject pages inside it.
Each leaf operation validates its arguments before filesystem access. The global
`-C, --chdir <dir>` is the only location flag: it runs dotspec as if started in
`<dir>`, and every relative path, positional or flag, resolves against the
effective working directory. Reads default to the enclosing project; `check`,
`sources` and `snapshot export` accept one directory to narrow it.
`check` also accepts a specification file and `sources` accepts a file for reverse lookup. `--all` means only "every discovered project" and exists only on
`check`. Choose [working or enclosing scope](../../internal/project/scope.go)
explicitly. The command handles the global directory change. Project operations
choose the scan and determine whether to compare the generated specification.
Flags may precede or follow positional arguments. `--` ends flag parsing.
Commands must work without interactive prompts.

`--json` is the only output switch. Give each command that returns a result a local `--json` flag with `addJSON`; never make it persistent, and leave it off `docs`, `help` and `completion`, which have no result to encode, and off `build`, which writes files. The [contract test](../../internal/cli/contracts_test.go) enforces both. For a command that already returns an artifact, such as `snapshot export`, write that artifact directly so a caller can redirect it to a file.

## Output and errors

- Primary results go to stdout. Check findings, including incomplete reports,
  are primary results. Invocation errors and ordinary command failures go to stderr.
- Write an error as `dotspec: <what>; <fix>`. A usage error ends with the help to
  consult, as in `see dotspec check --help`. A filesystem error names the path and
  the problem in plain words, never the failed system call; `Run` prints paths near
  the working directory relative to it.
- A completed check of a draft can suggest adding a performer and exit `0`. Authors can keep working with such a draft. A broken local link warrants exit `1` because the checker found an error in the material. If the checker could not read the file, it exits `2` because part of the requested inspection could not take place. Invalid invocations and output failures also use `2`. [Advice permits a successful check](../../specs/requirements/advice-permits-success.requirement.spec.md) · [Inspection report contract](../reference/inspection.md#check-specifications).
- Format results from typed data. Every JSON command result starts with
  `"schema_version": 1`; the snapshot carries the model's `model_version` and
  `representation_version` instead. Bump a result family's version only after a release
  changes it. Keys are stable snake case. Keep arrays empty instead of null. Missing
  associations may be null. Every `location` has the same shape and carries `path`.
- Text paths are relative to the working directory, so any specification path
  printed by `list` or `sources` can be pasted into `check`; JSON paths are
  absolute. Include source positions and stable diagnostic IDs when available. Never
  invent source positions.
- Text output is prose for a reader, not a dump of the JSON. Print no enum values
  such as `blocked-by-source`; state them in words. Omit an incidental field that
  has no value rather than printing `None`; where the missing value is the subject,
  say so in a sentence, as in "No associated system".
- A text report leads with what the reader acts on. `check` prints its findings,
  then one summary line with the scope, completeness and counts, then the context
  files. A blocked `build` leads with `Specification not written: N source errors`.
  `sources` names each project once, above the files it contains, and prints a
  named source or procedure with its declared purpose rather than as a bare
  reference.
- Use Cobra's plain help and shell completions. Attach the output writer before
  initializing completion commands because Cobra captures it during setup.
  Keep severity and diagnostic IDs readable in plain text.
- A write command reports what it created. `init` and `new` must not overwrite an
  existing manifest, specification or adopted quality attribute, or follow symlinked
  metadata directories.

## Verification

From the root of a checkout with the pinned tools installed, run `mise exec -- go test ./internal/cli -run TestDeclaredCommandExamples`. If your example fails, compare its flags with the command definition and its input paths with the test fixture. Fix the invocation or supply the missing fixture, then rerun.

When you rename or remove a command or flag, run `mise exec -- go test ./internal/cli -run 'TestDocumentedInvocationsResolve|TestCommandReferenceFragmentsResolve'`. The [invocation reference test](../../internal/cli/references_test.go) resolves every `dotspec` invocation, or `go run .` from the checkout, written in code spans and shell blocks of the handbook, reference, maintainer docs (except plans), model and skill pages, specifications, example walkthroughs, README and Contributing. It also resolves every command named in a Go string after a cue such as "run" or "use"; write `dotspec` before a command named in help or a diagnostic so the test can find it. It also checks each link to a `cli.md#dotspec-*` heading. Update each reported reference to the current command.

For a change in process behavior, extend the relevant script in `internal/integration/testdata/`. Assert the exact exit status and both output streams. For example, the diagnostics script checks three different outcomes for a draft, a malformed specification and an unavailable source. Run it with `mise exec -- go test ./internal/integration -run TestCLI/diagnostics`. For another script, substitute its filename without the extension. [Diagnostics scenario](../../internal/integration/testdata/diagnostics.txtar).

Test a changed JSON result by parsing its fields. Include empty results, output failure, flag placement or current-directory behavior when they affect the change. Regenerate and review the public reference and command output examples from the checkout with `mise run generate`. [Contributor workflow](../../CONTRIBUTING.md#cli-changes-and-generated-artifacts).

Keep parser and checker logic independent of command presentation. Add a dependency
only for an actual boundary or capability; shared document extraction stays in
Goldmark and type-specific meaning stays in the type packages.
