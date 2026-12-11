# Generate specification reports

Run `build` after editing a source, changing a linked definition or collecting verification results. From the directory containing `dotspec.yaml`, run the following commands.

```sh
dotspec build
dotspec check
```

Open the entry point printed by the build. In [Booking desk](booking-desk-tour.md), it’s `specification/booking-desk.system.spec-report.md`. Follow the requirement to its criterion, then follow **View source** back to the file you edited.

## Review the output

Look at the files written or removed under `specification/` and the [instruction files](agent-instructions.md) the build updated. Check the diff for unexpected changes to links, titles and examples. Commit the updated sources and generated files together.

If the wording is wrong, edit its source and rebuild. If the build reports a source error, [fix that finding](resolve-errors.md) before relying on the old report. A whole-project check can also detect [stale generated files](repair-a-stale-specification.md).

See [Generated files](../../reference/generated-specification.md) for output paths, links and ownership rules.
