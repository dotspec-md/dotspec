# Define acceptance criteria

Choose an observation that can distinguish a correct result from a plausible defect. Put it under **Criterion** in the requirement.

## Start with the state that matters

For [Prevent a second reservation](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md), write down the first guest’s confirmation number before making the second request. Otherwise you can count the reservations afterward and still miss that the guest changed.

| Second response | Reservations remaining | Verdict |
| --- | --- | --- |
| Declined | Exactly the original one | Pass for this case |
| Declined | None | Fail |
| Declined | One for a different guest | Fail |
| Accepted | Exactly the original one | Fail |

## Choose the limits

The first confirmation must precede the second request. Two simultaneous requests need a separate decision. If the reviewer can’t inspect the original reservation, record that the check was inconclusive.

For a measured quality, include the workload, measurement and threshold. See [Specify measurable quality requirements](specify-quality-requirements.md). When two reviewers agree on what to observe, [connect the procedure](associate-verification-procedures.md).
