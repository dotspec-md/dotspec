# Explore Booking desk

Can a hotel decline a second request and still get the booking wrong? This two-file example shows how to settle the question before writing code.

## Read the generated specification

1. Open [Booking desk](../../../examples/booking-desk/specification/systems/booking-desk/booking-desk.system.spec-report.md). Check the scope. Does the desk collect payment?
2. Under **Requirements**, open [Prevent a second reservation](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md). Read the statement, then try to specify the contents of the reservation list after the second request.
3. Compare your answer with **Criterion**. There must be exactly one reservation, and it must be the original one. Merely counting the reservations would miss a change of guest.

## Find the editable source

Follow **View source** from the requirement. The source holds the decision and a link to the system. The report gives you the return trip from the system to the requirement.

[Build the example locally](build-your-first-specification.md) to write both files and try a change. For an example with running software and tests, [explore To-do](todo-tour.md).
