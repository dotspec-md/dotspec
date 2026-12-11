# Create and list specifications

Use `new` to create a draft and `list` to find existing specifications of one kind.

In a fresh directory, start a hotel project. Unlike the worked example, this project begins with only a system draft.

```sh
dotspec init "Booking desk"
dotspec list system
dotspec new requirement avoid-double-booking
dotspec list requirement
```

The last command should identify the new file under Booking desk. Open the path it prints. Keep the frontmatter, give the requirement a title that names the behavior and replace the starter content. [Write a booking requirement from scratch](write-a-booking-requirement.md) shows the completed file.

## Confirm the owner

If you expected the requirement under a different system, check the link in the draft before adding more content. For a component in a subdirectory, [specify its parent](../specifications/components.md) explicitly when the directory alone leaves the choice ambiguous.

Run `dotspec new --help` for supported kinds. Use [Choose a specification type](choose-a-specification-type.md) when you’re unsure which kind fits the decision.
