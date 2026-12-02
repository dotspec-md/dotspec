# Generated specification is stale (spec.stale)

A project-wide check reports `spec.stale` when a generated page differs from what the current sources would produce. Read the path in the finding. If the intended wording belongs in the product specification, edit its source under `specs/`.

From the project directory, rebuild and check again.

```sh
dotspec build
dotspec check
```

If the build reports a source error, fix the named file and repeat. Review the generated diff and commit the source and report together. In CI, run the check against the committed report before any rebuild so the job can detect stale output. To try the failure and recovery in a sample project, follow [Write a booking requirement from scratch](write-a-booking-requirement.md#fix-a-stale-report).
