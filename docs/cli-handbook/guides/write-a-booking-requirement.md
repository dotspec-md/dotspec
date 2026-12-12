# Start your own project

Start in an empty directory. This guide uses a hotel booking desk as an example. Substitute your system’s name, follow the paths printed by the CLI and choose a decision your system needs to make.

## Create the system

```sh
dotspec init "Booking desk"
```

Open `specs/booking-desk.system.spec.md`. Keep the title and headings. Replace the three starter paragraphs with these details.

| Heading | What to write |
| --- | --- |
| Description | The booking desk records room reservations for a small hotel. |
| Purpose | Guests need to know whether a room will be waiting for them. |
| Scope | The front desk confirms or declines requests for a room and night. The hotel takes payment at check-in. |

## Add a requirement

From the same directory, create a requirement.

```sh
dotspec new requirement avoid-double-booking
```

Replace the contents of `specs/requirements/avoid-double-booking.requirement.spec.md` with the following Markdown.

```markdown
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

Suppose the desk declines the second request but cancels the first booking in the process. The second guest saw the expected response. The reservation list tells you why the result still fails the criterion.

## Read what you built

```sh
dotspec build
dotspec check
```

```text
specs/requirements/avoid-double-booking.requirement.spec.md          # edit
specification/booking-desk.system.spec-report.md                     # open first
specification/requirements/prevent-a-second-reservation.requirement.spec-report.md
```

Open the system report and under **Requirements** choose **Prevent a second reservation**. A teammate can now read the expected response, the condition and the example together. **View source** takes them back to the file you edited.

## Fix a stale report

In the requirement source, change the rationale to “A guest with a confirmation needs to be able to rely on it.” Save the file and run `dotspec check` before rebuilding. Among the findings you should see:

```text
error [spec.stale]
generated page is stale; run dotspec build in this project
```

Run `dotspec build` and then `dotspec check`. The check should now report zero errors. Reopen the requirement report to see the new rationale. Commit `dotspec.yaml`, `specs/`, `AGENTS.md`, and `specification/` together.

[Repair a stale specification](repair-a-stale-specification.md) explains this finding.

To see a requirement checked against a running application, follow [What survives a restart?](check-what-survives-a-restart.md). To write your own criterion, use [Write an assessable requirement](../specifications/requirements.md#write-a-requirement).
