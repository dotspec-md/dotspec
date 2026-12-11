# Repair broken references

Find the link in the editable source. A generated report can point you to the declaration, but an edit to the report disappears on the next build.

## Check the destination

- **File** — Resolve a relative link from the directory of the file that contains it. Check spelling and case against the tracked path.
- **Heading** — Open the target document. Was the heading renamed or moved? Update the fragment and confirm it selects the intended passage.
- **Named source** — Compare the link with the declaration in the owning file. A reference to a named specification needs the correct local anchor.

For example, the Booking desk requirement lives in `specs/requirements/`. Its link to the system uses `../booking-desk.system.spec.md`. Adding another `../` would take it outside `specs/`.

## Check the other direction

If a file moved, [look for incoming references](discover-sources.md) at the new path and search the repository for the old one. An unresolved old link may be absent from the new file’s references.

From the project root, rebuild and run `dotspec check`. Follow the repaired link from the report and confirm it reaches the original decision.
