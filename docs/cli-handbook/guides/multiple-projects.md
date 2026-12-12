# Work with multiple projects

Start with one project for the product you want to describe. Decide what belongs together before adding a manifest.

| What does the team need to describe? | What to declare |
| --- | --- |
| A responsibility within a design, such as storing reservations | A [component](../specifications/components.md) with a system or component as its parent |
| A constituent with its own purpose, scope and requirements, such as a reservation service within a booking system | A [subsystem](../specifications/systems.md) with a system as its parent |
| An independent product or an example application with its own publication | A project with its own `dotspec.yaml` |

## Resolve multiple roots

If `dotspec check` reports `project.multiple-roots`, read the purpose and scope of each listed system. Each project that describes systems needs one local root. Keep each system or component in its own directory, with its declaration directly under [`specs/`](../../reference/layout.md).

**For a subsystem**, add a **Part of** section to its existing system source. Link to the immediate parent relative to that source. For example, in `service/specs/reservations.system.spec.md` you could write the following.

```markdown
## Part of

[Booking desk](../../specs/booking-desk.system.spec.md)
```

Run `dotspec build` and `dotspec check` at the project root. Open `specification/booking-desk.system.spec-report.md` and follow **Architecture** to `systems/reservations/reservations.system.spec-report.md`. A subdirectory alone establishes no **Part of** relationship.

**For an independent system**, choose a directory containing that system and its sources. If the system already exists, place a minimal `dotspec.yaml` there. For example, use this file for a project called Kiosk.

```yaml
name: kiosk
```

Choose a unique project name. The new manifest separates the whole subtree from the parent scan. Review any shared requirements and make cross-project links explicit. Use `dotspec init "Kiosk"` only when starting a new system. A repository that contains only separate child projects needs no root manifest.

## Update just one report

Each project publishes in its own `specification/` directory beside its manifest. In the dotspec checkout the CLI, Booking desk and To-do each have their own project. Try these commands from the repository root, substituting the relevant child directory in your repository.

```sh
dotspec check
dotspec -C examples/todo build
dotspec -C examples/todo check
dotspec check --all
```

The first command checks the CLI and skips nested projects. The next two publish and check To-do alone. The last checks all three projects independently. When you split a project, rebuild each affected project before the workspace check. Review and commit the moved reports and updated links together. See [workspace boundaries](../../reference/workspaces.md) for discovery and cross-project references.
