# Find sources and incoming references

Use `sources` when a decision lives in another file or you need to know who references a file you plan to move.

In the root of [Booking desk](booking-desk-tour.md), start with the project inventory, then ask about the system file.

```sh
dotspec sources
dotspec sources specs/booking-desk.system.spec.md
```

The requirement points to the system under **Applies to**. Selecting the file lets you work backward from the system to the declaration that references it.

## Find users of a procedure

If you’ve [added the manual review](associate-verification-procedures.md), run this command from the same directory.

```sh
dotspec sources review.md --json
```

Locate the reference from the booking requirement. Check the role of the reference before editing. Changing a procedure can change how you verify a decision. Changing a governing file can change the decision itself.

A directory argument limits discovery to a subtree. For coverage across projects, inspect each relevant project. See [Discover specification sources](../../reference/inspection.md#discover-specification-sources) for the inventory fields.
