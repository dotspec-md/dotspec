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

If you expected a different system, check which system encloses the draft directory. When creating a component, always [specify its parent](../specifications/components.md) with `--part-of`.

Run `dotspec new --help` for supported kinds. Use [Choose a specification type](choose-a-specification-type.md) when you’re unsure which kind fits the decision.
