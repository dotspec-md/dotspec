# Build your first specification

## Create the system

Two guests ask for Room 12 on the same night. The first guest already has a confirmation. What must the hotel do for each guest?

Open a new, empty directory in your terminal. Run all the commands in this directory.

```sh
dotspec init "Booking desk"
```

You now have a project file, `dotspec.yaml`, and a system draft. Open `specs/booking-desk.system.spec.md` in your editor. Replace its contents with this Markdown and save.

```markdown wrap
---
type: system-spec
---

# Booking desk

## Description

The booking desk records room reservations for a small hotel.

## Purpose

Guests need to know whether a room will be waiting for them.

## Scope

The front desk confirms or declines requests for a room and night. The hotel takes payment at check-in.
```

## Add a requirement

```sh
dotspec new requirement avoid-double-booking
```

Replace the contents of `specs/requirements/avoid-double-booking.requirement.spec.md` with this Markdown and save.

```markdown wrap
---
type: requirement-spec
---

# Prevent a second reservation

## Statement

If a room already has a confirmed reservation for a night, the booking desk must decline a second request for that room and night and keep the original reservation.

## Applies to

**Targets:** [Booking desk](../booking-desk.system.spec.md).

### Conditions

The first guest has received confirmation before the second request arrives.

## Criterion

Given a confirmed reservation for Room 12 on 5 June, request Room 12 for the same night as a second guest. The second guest receives a decline. The reservation list for Room 12 on 5 June contains exactly the original reservation.

## Rationale

Both guests need to know whether they have a room before they travel.
```

Suppose the desk declines the second request but cancels the first booking in the process. Which sentence in **Criterion** catches the mistake?

## Build and check

```sh
dotspec build
dotspec check
```

Expect zero errors. Open the system report named by `dotspec build` and follow **Requirements → Prevent a second reservation**. Compare your report with the [worked report](../../../examples/booking-desk/specification/systems/booking-desk/requirements/prevent-a-second-reservation.requirement.spec-report.md). Both guests’ outcomes should be clear.

## Change the requirement

The hotel now wants to help the second guest find a different room. Follow **View source** back to the requirement under `specs/`. Add one sentence at the end of each of these sections.

**Statement**

> After declining a second request, the desk must offer to check another room.

**Criterion**

> The second guest receives an offer to check another room.

Save the file. Before rebuilding, run the check again.

```sh
dotspec check
```

This time expect an error marked `spec.stale`. The published report still describes the earlier promise.

## Fix a stale report

```sh
dotspec build
dotspec check
```

Expect zero errors. Reopen the requirement report. Both sections should mention the offer, and the first guest should still have Room 12.

For your own project, start in its root with your system’s name. Choose a decision and [write a criterion](../specifications/requirements.md#write-a-requirement) that would catch a mistake. Review and commit `dotspec.yaml`, `specs/`, the project’s [agent instructions](agent-instructions.md) and `specification/` together.

To see a requirement checked against a running application, follow [What survives a restart?](check-what-survives-a-restart.md).
