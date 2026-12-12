---
generated_by: dotspec
---
[dotspec](<../../dotspec.system.spec-report.md>) › [Source inspection](<source-inspection.component.spec-report.md>)

# Requirements

- [Connect requirements to system qualities](<../../requirements/connect-requirements-to-system-qualities.requirement.spec-report.md>) — Resolve each classification against that system’s declarations. Identify missing attributes so a contributor can correct the reference or adopt the intended term.
- [Continue checking after a structural error](<../../requirements/continue-after-invalid-spec.requirement.spec-report.md>) — When a discovered specification contains a structural error, dotspec must continue inspecting the remaining discovered specifications.
- [Distinguish governing sources from contextual references](<../../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>) — The inventory must preserve who declared a source, what it defines, which procedures assess it and where it was cited for context. …
- [Find direct references to a source](<../../requirements/find-direct-references-to-a-source.requirement.spec-report.md>) — Return the direct incoming references in the file’s enclosing project, using the invoking project for a shared file outside a project. …
- [Inspection preserves source material](<../../requirements/inspection-preserves-source.requirement.spec-report.md>) — Inspection must leave source-file contents and paths unchanged, without creating, deleting, or renaming source files.
- [Isolate specification projects in a workspace](<../../requirements/isolate-specification-projects-in-a-workspace.requirement.spec-report.md>) — Each dotspec.yaml declares the name of the specification project rooted in its directory. …
- [Locate the reference that needs correction](<../../requirements/locate-the-reference-that-needs-correction.requirement.spec-report.md>) — The finding must identify the referring location and the address that failed so the contributor can correct the reference from the report.
- [Repeated inspections produce equivalent reports](<../../requirements/repeatable-inspection.requirement.spec-report.md>) — Repeated inspections must produce equivalent structured reports, including the ordering of array elements.
- [Resolve references to files and definitions](<../../requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>) — Check direct local references against the addressed file and, for supported fragments, the indicated heading, identifier or native definition. …
