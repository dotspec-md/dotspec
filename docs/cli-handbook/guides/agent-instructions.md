# Link agent instructions to the report

In a new project’s root, run `dotspec init "<system name>"` with the system’s name. It adds a **System specification** section to `AGENTS.md`, creating the file if necessary. Existing instructions and sections maintained by other tools can stay. Use `--no-agent-instructions` only when project policy forbids that edit or another mechanism already supplies equivalent guidance.

## Review the link

Run `dotspec build` from the project root. Follow the link in `AGENTS.md` to the named system report. If initialization asked for review, check for an existing section or a shared file before adding anything. For a different instruction file, adjust the relative path from that file’s directory.

For example, a team starting with Booking desk can use this guidance.

```markdown
## System specification

Start with the [system specification](specification/systems/booking-desk/booking-desk.system.spec-report.md).
Follow links to governing sources and verification procedures. Coverage is partial.
Preserve existing decisions and edit the source that owns each decision.

After editing specification sources, run `dotspec build` and `dotspec check`
from the project root. Keep reports with their sources. Use `dotspec docs`
for authoring guidance.
```

The team owns this section. Build and check leave it alone. Update the link if the system source is renamed or the instructions move. Adding another independently named root system preserves the first system’s path. For team-wide guidance across systems, link to the [project index](../../reference/generated-specification.md#read-the-generated-files).

## Update an existing installation

If the manifest selected instruction files in an earlier release, remove `build.agent_instruction_files` and any empty `build` mapping. Run `dotspec build` at the project root. Review the links in the files your team uses, including any previous managed sections. Remove obsolete marker comments and keep the guidance you want. A project with equivalent instructions elsewhere can leave `AGENTS.md` alone.

Use [Work with coding agents](work-with-coding-agents.md) to check what a fresh session can find.
