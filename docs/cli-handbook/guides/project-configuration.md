# Configure a project

Put `dotspec.yaml` at the root of the files you want to check and publish together. Each project describing systems has one local root system. Use [separate projects](multiple-projects.md) for independent systems. In a fresh directory, create the manifest and a system draft with one command.

```sh
dotspec init "Booking desk"
```

The resulting manifest can be as small as this.

```yaml
name: booking-desk
```

The project name identifies the selection in workspace checks. The system title is what readers see in the report. Use `--name` with `init` if you need a different project name.

## Choose what to publish

Keep the default for a shared project. A build publishes the decisions together and a whole-project check detects stale reports. If a project deliberately distributes only sources, disable publication in its manifest.

```yaml
name: booking-desk
build:
  enabled: false
```

Disabling publication prevents builds and skips freshness checks. It leaves existing reports in place. A project check still validates authored files and their system hierarchy. To resume, remove the `build` section, then run `dotspec build` and `dotspec check`.

By default, dotspec discovers conventional specification files. Add [`specification_patterns`](catalog-a-specification.md) only to include additional native files in catalog checks. Remove the patterns to return to conventional discovery.

From the project root, run `dotspec check`. Read the project name and generated specification status in the summary. If you expected another project, look for a nearer manifest.

[Workspace boundaries](../../reference/workspaces.md) covers nested projects and [file formats and naming](../../reference/layout.md) explains where to keep the sources.
