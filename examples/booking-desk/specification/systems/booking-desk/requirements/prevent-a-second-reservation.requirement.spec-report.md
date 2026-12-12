---
generated_by: dotspec
type: requirement-spec-report
source: "../../../../specs/requirements/avoid-double-booking.requirement.spec.md#prevent-a-second-reservation"
---
[Booking desk](<../booking-desk.system.spec-report.md>) › [Requirements](<../booking-desk.system.spec-report.md#requirements>)

# Prevent a second reservation

## Statement

If a room already has a confirmed reservation for a night, the booking desk must decline a second request for that room and night and keep the original reservation.

## Applies to

**Targets:** [Booking desk](<../booking-desk.system.spec-report.md>).

### Conditions

The first guest has received confirmation before the second request arrives.

## Criterion

Given a confirmed reservation for Room 12 on 5 June, request Room 12 for the same night as a second guest. The second guest receives a decline. The reservation list for Room 12 on 5 June contains exactly the original reservation.

## Rationale

Both guests need to know whether they have a room before they travel.

---

[View source](<../../../../specs/requirements/avoid-double-booking.requirement.spec.md#prevent-a-second-reservation>)
