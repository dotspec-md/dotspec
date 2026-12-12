# Write effective requirements

Look for a response that would satisfy the words but disappoint the person who asked. Use that counterexample to make the requirement more precise.

## What could still go wrong?

“Prevent double bookings” leaves a choice. A hotel could reject the second guest and accidentally cancel the original booking. There would still be no double booking.

The [Booking desk requirement](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md) settles both decisions.

> If a room already has a confirmed reservation for a night, the booking desk must decline a second request for that room and night and keep the original reservation.

## Give a reviewer a way to decide

- In **Statement**, say when the requirement applies, who acts and what must be observable.
- In **Applies to**, identify the target and any conditions that limit the claim.
- In **Criterion**, choose specific inputs and identify every observation needed for a verdict. Check both the reply to the second guest and the reservation still held for the first.

Try a request for the same room on Saturday. This requirement alone doesn’t decide whether to accept it. If that matters, agree on the separate availability conditions.

[Write the booking requirement from scratch](build-your-first-specification.md) or consult the [requirement format](../specifications/requirements.md).
