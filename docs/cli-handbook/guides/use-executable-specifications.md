# Use executable specifications

Decide whether the executable cases define the behavior or check a decision made elsewhere. That choice tells a maintainer what to edit first.

## When the cases define the behavior

In [Follow-ups](../../../examples/todo/specs/features/follow-up.feature.spec.md), the Go date suite defines which calendar dates the owner can enter. The feature names the suite in its frontmatter.

```yaml
specifications:
  - name: Calendar dates accepted for follow-up
    defines: requirements
    source: ../../app/internal/tasklists/follow_up_date_test.go
```

The [suite](../../../examples/todo/app/internal/tasklists/follow_up_date_test.go) accepts 29 February 2000 and rejects 29 February 1900. Changing an expected answer here changes the specification.

## When a test checks a decision

The [follow-up rule](../../../examples/todo/specs/rules/follow-up.rule.spec.md) names a CSV table as the authority for when a reply is due. The acceptance procedure appears under that table’s **verification**. Change the table to revise the policy. Run the procedure to see whether the app follows it.

Ask a reviewer where to resolve a disagreement between the code and a case. If you get two answers, clarify the [governing source](../explanations/specification-sources.md). Your test runner executes the cases independently of dotspec.
