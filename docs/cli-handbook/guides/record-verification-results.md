# Record verification results

Publish the outcome of a check alongside the revision and conditions it actually exercised. Keep the run record separate from the procedure so you can report another run without editing the requirement.

## Select what to assess

After [adding the manual Booking desk check](associate-verification-procedures.md), place this example in `verification-results.json` beside `dotspec.yaml`. Substitute the revision and conditions you want to review.

```json
{
  "selection": {
    "product_revision": "desk-42",
    "conditions": "single desk, sequential requests"
  },
  "results": []
}
```

From that directory, run `dotspec build`. The requirement should show that the selected check lacks a result. Booking desk ships as a specification example. You need a booking implementation to observe an actual run.

## Add an observation

Suppose the second guest received a decline but the original reservation disappeared. Save the observations in `evidence/desk-42.md`. An entry inside the `results` array for that run would look like this.

```json
{
  "subject": "specs/requirements/avoid-double-booking.requirement.spec.md",
  "procedure": "review.md",
  "product_revision": "desk-42",
  "conditions": "single desk, sequential requests",
  "outcome": "fail",
  "observation": "evidence/desk-42.md"
}
```

Use project-relative addresses here. Run `dotspec build` and `dotspec check` again. Open **Verification** and follow the observation link. Compare the recorded facts with the criterion before [interpreting the result](interpret-results.md).

[Verification results format](../../reference/verification-results.md) covers optional specification revisions and named sources.
