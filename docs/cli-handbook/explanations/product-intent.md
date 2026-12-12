# Product intent

If you replaced the implementation tomorrow, what would the next team need to know? Start with the decisions you would keep. Together they describe the product’s intent.

A hotel might replace its reservation database. The new team still needs to know what confirmation means to a guest. After a second request for the room, the original reservation must remain. The database table name can change.

## Where to find intent

Look across the specification. **Context** explains why guests rely on confirmation. **Functionality** describes requesting a room. **Requirements** settle what happens to an existing reservation. Even a **Design** decision can matter to the next team if someone depends on it.

## Where the boundary moves

Suppose a travel partner already uses the hotel's reservation identifier to look up bookings. Changing that identifier now affects another system. Record the agreement in the interface contract and describe who relies on it.

| Decision | What should survive? |
| --- | --- |
| Why the desk exists | Guests can plan travel once they have confirmation. |
| What the desk must do | Decline a conflicting request and preserve the confirmed reservation. |
| How to recognize a violation | Look up the room and night after the decline. A missing or replaced reservation fails the criterion. |
| How the current implementation works | Keep the implementation detail with the code unless another party relies on it. |

## How much to write

Describe enough that two people can predict the result of the difficult case. If they disagree about simultaneous requests, record an open question. The [booking example](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md) only covers requests that arrive after confirmation.

Next, decide [where to record the decision](what-belongs-in-a-specification.md).
