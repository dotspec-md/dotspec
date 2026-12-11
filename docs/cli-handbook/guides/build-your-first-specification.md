# Build your first specification

## Open a worked requirement

With dotspec installed, open a directory where you keep projects. Choose one that does not already contain a `booking-desk` entry. Run the following command.

```sh
dotspec init --example booking-desk
```

Open the requirement report printed by the command. Under **Statement**, see what happens when two guests request the same room. Under **Criterion**, see which reservation must remain on the books.

## Change the criterion

Suppose the hotel now wants the desk to offer help finding another room. Open the source file printed by the command. Add the following sentence to **Statement**.

> After declining a second request, the desk must offer to check another room.

Under **Criterion**, add what the second guest should see.

> The second guest receives an offer to check another room.

Save the file. From the directory that contains `booking-desk`, run the following commands.

```sh
dotspec -C booking-desk build
dotspec -C booking-desk check
```

Reopen the report. Confirm the offer appears under both **Statement** and **Criterion** and the first guest still keeps Room 12. To start a project with your own system name, follow [Write a booking requirement from scratch](write-a-booking-requirement.md).
