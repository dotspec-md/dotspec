# Build your first specification

## Create the example

In your terminal, open the directory where you want to create `booking-desk`.

```sh wrap
dotspec init --example booking-desk
```

Read the report named in your terminal. When a second guest asks for Room 12, the desk must decline the request **and keep the first reservation**. [Preview the report](../../../examples/booking-desk/specification/requirements/prevent-a-second-reservation.requirement.spec-report.md).

## Change the requirement

The hotel now wants to help the second guest find a different room. Open the source file listed under **Edit**. Add one sentence to each section.

**Statement**

> After declining a second request, the desk must offer to check another room.

**Criterion**

> The second guest receives an offer to check another room.

Save the file. From the folder that contains `booking-desk`, run these commands.

```sh wrap
dotspec -C booking-desk build
dotspec -C booking-desk check
```

Expect zero errors. Reopen the local report. Both sections should mention the offer, and the first guest should still have Room 12.

[Start your own project](write-a-booking-requirement.md)
