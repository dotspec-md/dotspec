# Revise a requirement

Write down one example that should change and one that should stay the same. Confirm both before editing.

Suppose the hotel now wants to offer an alternative room after declining a second booking. The original guest must keep Room 12. Nothing authorizes the hotel to book another room automatically.

## Edit the decision

1. Open [Prevent a second reservation](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md) and follow **View source**.
2. Decide whether offering an alternative is part of the same obligation. If the offer depends on other inventory or can ship independently, give it a separate requirement.
3. Update the relevant statement and criterion together. In the new case, check the offer and the absence of an unrequested booking. Keep the original reservation check.
4. Update the procedure that exercises the change. A result recorded against the earlier wording may only cover the original case.

From the project root, run `dotspec build` and `dotspec check`. Review the source and generated changes side by side. Can a reader tell which requests now get a different response?

[Try an edit in Booking desk](build-your-first-specification.md).
