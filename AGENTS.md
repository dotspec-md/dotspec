# Working on dotspec

Use the [dotspec handbook](docs/cli-handbook/README.md) to choose an authoring guide or worked example. For changes to domain meaning or authoring advice, consult [Maintaining the handbook](docs/maintainers/handbook.md) for the principles, sources, and review questions.

Breaking changes are acceptable. Do not introduce backward compatibility mechanisms.

<!-- axm:knowledge -->
## Knowledge Bundles

Use `axm knowledge concepts --help` to search, read, and explore these bundles.

### @craigsmitham

| Bundle | Description |
| --- | --- |
| [docs](agent_extensions/registry.agentxm.ai/@craigsmitham/knowledge/docs/src/index.md) | Explainers, authoring guides, and patterns for documentation across domains, including knowledge bases, product guides, and reusable checklists |
<!-- /axm:knowledge -->

## System specification

Start with the [system specification](<specification/systems/dotspec/dotspec.system.spec-report.md>) when planning, implementing or reviewing behavior changes. Follow its links to governing sources and verification procedures.

The specification may cover only part of the project. Preserve existing authoritative sources and record each decision in the source that owns it.

After editing specification sources, run `dotspec build` and `dotspec check` from the project root. Keep generated reports with their sources. Use `dotspec docs` for authoring guidance.
<!-- axm:rules -->
## Minimize conceptual complexity

Treat the existing architecture as revisable. Before adding complexity,
consider how you would design the system if all current requirements
were known from the beginning.

Prefer eliminating concepts, mechanisms, distinctions and decisions
over introducing abstractions to manage them. Give each decision one
owner, derive consequences from authoritative state, and make invalid
states impossible where practical.

When fixing defects or adding capabilities, reconsider the underlying
design before adding flags, special cases or coordination mechanisms.
Remove everything that loses its purpose.

Choose the simplest design that preserves required functionality,
safety, performance and quality. Optimize for how little a contributor
must understand and change to extend the system.
<!-- /axm:rules -->
