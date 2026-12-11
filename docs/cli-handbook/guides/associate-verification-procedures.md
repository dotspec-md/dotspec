# Associate verification procedures

Declare a repeatable check on the subject it exercises. Keep its instructions in a file that someone else can open.

## Add a manual check to Booking desk

In the project created by [Build your first specification](build-your-first-specification.md), create `review.md` beside `dotspec.yaml`. Describe how to confirm Room 12, record the reservation, make a second request for the same night and compare both the reply and remaining record.

Edit the existing frontmatter in `specs/requirements/avoid-double-booking.requirement.spec.md`.

```yaml
---
type: requirement-spec
verification:
  - name: Check the decline and the original reservation
    source: ../../review.md
---
```

Resolve the path from the declaring file. If one file contains several checks, select the relevant heading or function. The [restart requirement](../../../examples/todo/specs/requirements/restart.requirement.spec.md) names four functions in one file.

From the Booking desk project root, run `dotspec build` and `dotspec check`. Open **Verification** in the generated requirement and follow the link to the instructions. This confirms the procedure is reachable. [Record the result](record-verification-results.md) separately when someone performs it.
