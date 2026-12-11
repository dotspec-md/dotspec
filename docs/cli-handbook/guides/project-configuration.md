# Configure a project

Put `dotspec.yaml` at the root of the files you want to check and publish together. In a fresh directory, create the manifest and a system draft with one command.

```sh
dotspec init "Booking desk"
```

The resulting manifest can be as small as this.

```yaml
name: booking-desk
```

The project name identifies the selection in workspace checks. The system title is what readers see in the report. Use `--name` with `init` if you need a different project name.

## Choose what to publish

By default, `dotspec build` writes a linked specification and updates [agent instructions](agent-instructions.md). To check only the sources, use this manifest.

```yaml
name: booking-desk
build:
  enabled: false
```

From the project root, run `dotspec check`. Read the project name and generated specification status in the summary. If you expected another project, look for a nearer manifest.

[Workspace boundaries](../../reference/workspaces.md) covers nested projects and [file formats and naming](../../reference/layout.md) explains where to keep the sources.
