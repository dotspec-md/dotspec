# dotspec

Write software requirements in Markdown alongside your code. dotspec builds a browsable specification from your repository. Follow a feature to the requirements it groups, the contracts that define its behavior and the tests that check it.

## Set up dotspec with your agent

Paste this prompt into a coding agent with terminal access in your repository.

```text
Follow `https://dotspec.md/setup.md` to set up dotspec in this repository.
```

The [setup guide](mintlify/setup.mdx) reuses or installs the CLI and starts a minimal specification. To leave the repository unchanged, ask the agent to follow the same guide to install or upgrade the CLI only.

## Manual installation

**macOS, Linux or WSL**

```sh
export PATH="$HOME/.dotspec/bin:$PATH"
curl -fsSL https://dotspec.md/install.sh | sh
```

**Windows PowerShell**

```powershell
irm https://dotspec.md/install.ps1 | iex
```

The installer prints the installed version. [Other installation methods](https://dotspec.md/get-started/install#manual-installation)

## Upgrade

Run `dotspec upgrade --dry-run` to see which installation you are using and how to update it. Run `dotspec upgrade` to update the standalone CLI and embedded handbook. If your version predates this command, use your original installation method once.

## Build your first specification

Two guests ask for the same room. What should happen to the first guest’s reservation when the desk declines the second request?

Start in an empty directory.

```sh
dotspec init "Booking desk"
dotspec new requirement avoid-double-booking
```

Copy the Markdown from the [system](examples/booking-desk/specs/booking-desk.system.spec.md) and [requirement](examples/booking-desk/specs/requirements/avoid-double-booking.requirement.spec.md) into the two drafts. The [quickstart](https://dotspec.md/get-started/first-requirement#create-the-system) shows both edits. Save the files and run these commands in the same directory.

```sh
dotspec build
dotspec check
```

Open `specification/booking-desk.system.spec-report.md` and follow **Prevent a second reservation**. [Change the requirement](https://dotspec.md/get-started/first-requirement#change-the-requirement) · [Preview the finished report](examples/booking-desk/specification/requirements/prevent-a-second-reservation.requirement.spec-report.md).

Each independent product can have its [own project](docs/cli-handbook/guides/multiple-projects.md). Keep subsystems under the same root when they share a publication. [Update existing links after upgrading](docs/reference/generated-specification.md#move-an-existing-publication).

Already have Node.js? Run `npx dotspec@alpha docs job` to try the embedded handbook.

## What survives a restart?

After the To-do app confirms a save, restarting it on the same database must preserve a waiting task’s expected reply and follow-up date. The report links to the Python function that tests this behavior and shows whether a matching result has been recorded. [Read the requirement](examples/todo/specs/requirements/restart.requirement.spec.md#statement) · [Inspect the generated report](examples/todo/specification/requirements/preserve-tasks-across-restart.requirement.spec-report.md#verification) · [Run the restart example](https://dotspec.md/examples/restart#run-the-two-checks).

## Documentation

- [Choose an authoring guide](docs/cli-handbook/README.md) or run `dotspec docs` offline.
- [Look up a CLI command](docs/reference/cli.md).
- [Read dotspec’s own specification](specification/dotspec.system.spec-report.md).
- [Report a problem](https://github.com/dotspec-md/dotspec/issues) or [contribute to dotspec](CONTRIBUTING.md).

## License

[MIT License](LICENSE)
