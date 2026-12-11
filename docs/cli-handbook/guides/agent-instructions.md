# Link agent instructions to the report

Run `dotspec build` in a project with a system specification. Open the project’s agent instructions and follow the generated link. It should take you to the system report from the instruction file’s own directory.

By default the build looks for `AGENTS.md`, `CLAUDE.md` and `.claude/CLAUDE.md`. If none exists, it creates `AGENTS.md`. Keep team instructions outside the managed block so they survive the next build.

## Choose the files

To select specific destinations, add this setting to the existing `dotspec.yaml`. Merge it into any existing `build` section.

```yaml
build:
  agent_instruction_files:
    - AGENTS.md
    - .claude/CLAUDE.md
```

Build again and review the diff. To remove the managed blocks while continuing to generate reports, set `agent_instruction_files: []` and rebuild.

See [Generated files](../../reference/generated-specification.md#link-agent-instructions-to-the-specification) for shared files and imports. [Work with coding agents](work-with-coding-agents.md) gives a prompt to check that an agent can find the right decision.
