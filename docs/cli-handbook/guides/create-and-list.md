# Create and list specifications

Use `new` to create a draft and `list` to find existing specifications of one kind.

In a fresh directory, start a hotel project and list the files after each step.

```sh
dotspec init "Booking desk"
dotspec list system
dotspec new requirement avoid-double-booking
dotspec list requirement
```

The last command should identify the new file under Booking desk. Open the path it prints. Keep the frontmatter, give the requirement a title that names the behavior and replace the starter content. See the [completed requirement](build-your-first-specification.md#add-a-requirement).

## Confirm the owner

Use `dotspec list system` and `dotspec list component` to follow **Part of** links. When creating a [subsystem](../specifications/systems.md) or [component](../specifications/components.md), supply its parent with `--part-of`. A file can live outside its parent’s directory.

For a requirement, check its **Specification system** link. Without one, dotspec uses the nearest system or the system that owns the nearest component.

Run `dotspec new --help` for supported kinds. Use [Choose a specification type](choose-a-specification-type.md) when you’re unsure which kind fits the decision.
