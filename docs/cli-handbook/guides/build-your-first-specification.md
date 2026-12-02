# Build your first specification

## Open a worked requirement

With dotspec installed, open a directory where you keep projects. Choose one that does not already contain a `booking-desk` entry. Run the following command.

```sh
dotspec init --example booking-desk
```

Open the requirement report printed by the command. Under **Statement**, see what happens when two guests request the same room. Under **Criterion**, see which reservation must remain on the books.

## Change the promise

Open the source file printed by the command. Under **Criterion**, add this sentence.

> Offer to check another room for the second guest.

Save the file. From the directory that contains `booking-desk`, run the following commands.

```sh
dotspec -C booking-desk build
dotspec -C booking-desk check
```

Reopen the report and find the revised response under **Criterion**. To start a project with your own system name, follow [Write a booking requirement from scratch](write-a-booking-requirement.md).
