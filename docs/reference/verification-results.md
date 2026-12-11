# Verification results format

Place one JSON object in `verification-results.json` at the project root. The file is optional. Supply both `selection` and `results` when it exists. An empty array records that you selected a revision but have no runs to report.

```json
{
  "selection": {
    "product_revision": "build-42",
    "conditions": "local database, acknowledged writes"
  },
  "results": []
}
```

## Selection

| Field | Value |
| --- | --- |
| `product_revision` | Required nonempty string identifying the software being assessed |
| `conditions` | Required nonempty string identifying the circumstances of the run |
| `specification_revision` | Optional string identifying the specification used for comparison |

## Result

Each element in `results` describes one observation. Supply the run's revision and conditions to let the reader compare it with the selection.

| Field | Value |
| --- | --- |
| `subject` | Project-relative URI of the declaring Markdown file. Append `#specification.` and the declaration’s anchor name for a named native definition. |
| `procedure` | URI of the procedure as resolved from the project root. Preserve any fragment that selects a particular check. |
| `outcome` | `pass`, `fail` or `inconclusive` |
| `observation` | URI of the log, review note or other record of this run. Relative paths start at the project root. |
| `product_revision`, `conditions` | Actual values for the run. An unknown value leaves the observation outside the matching set. |
| `specification_revision` | Must match exactly when the selection specifies it. |

Unknown fields and invalid outcomes cause a build error. Each run keeps its own outcome. A matching failure is a result. An unobserved procedure has a gap. A run on another revision cannot fill that gap.

For a populated file, see [Record verification results](generated-specification.md#record-verification-results). To decide what you can conclude from several runs, see [Interpret results](../cli-handbook/guides/interpret-results.md).
