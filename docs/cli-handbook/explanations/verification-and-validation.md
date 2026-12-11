# Verification and validation

**Verification** asks whether a result meets a specified requirement. **Validation** asks whether that requirement and the product serve the people who depend on them.

Suppose the booking desk declines a second request and keeps the first guest’s reservation. A test that inspects both the response and the reservation list can verify those two outcomes for the case it ran. The hotel clerk might still need a way to offer an alternative room.

## Ask three different questions

| Question | Useful evidence | What remains open |
| --- | --- | --- |
| Can readers find the defined check? | A completed specification check resolves a procedure link. | Whether anyone ran it. |
| Did the change behave as specified? | A recorded run checked both outcomes on the proposed revision. | Cases outside the run, such as two simultaneous requests. |
| Will this work at the desk? | Clerks try a fully booked night and explain how they would help the second guest. | Whether other properties or guest groups have different needs. |

A procedure describes how to check something. An observation records what happened on a particular occasion. Keep both available so a reviewer can tell what a result covers.

[Define acceptance criteria](../guides/define-acceptance-criteria.md) or [interpret recorded results](../guides/interpret-results.md).
