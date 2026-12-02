# dotspec

dotspec helps teams record what their software must do and why. Write requirements in Markdown alongside your code. The CLI builds one specification where readers can follow a promise to the model or contract that defines it, or to the test that checks it.

## Install the alpha

**macOS, Linux or WSL**

```sh
export PATH="$HOME/.dotspec/bin:$PATH"
curl -fsSL https://dotspec.md/install.sh | sh
```

**Windows PowerShell**

```powershell
irm https://dotspec.md/install.ps1 | iex
```

The installer prints the installed version. From a directory where you keep projects, build your first specification:

```sh
dotspec init --example booking-desk
```

Open the requirement report named in the output to see what the booking desk promises when two guests request the same room. [Change the promise](https://dotspec.md/get-started/first-requirement#change-the-promise) · [Preview the finished report](examples/booking-desk/specification/requirements/prevent-a-second-reservation.requirement.spec-report.md) · [Other install methods and installer source](https://dotspec.md/get-started/install).

Already have Node.js? Run `npx dotspec@alpha docs job` to try the embedded handbook.

## What survives a restart?

After the To-do app confirms a save, restarting it on the same database must preserve a waiting task’s expected reply and follow-up date. The report links to the Python function that tests this promise and shows whether a matching result has been recorded. [Read the requirement](examples/todo/specs/requirements/restart.requirement.spec.md#statement) · [Inspect the generated report](examples/todo/specification/requirements/preserve-tasks-across-restart.requirement.spec-report.md#verification) · [Run the restart example](https://dotspec.md/examples/restart#run-the-two-checks).

## Documentation

- [Choose an authoring guide](docs/cli-handbook/README.md) or run `dotspec docs` offline.
- [Look up a CLI command](docs/reference/cli.md).
- [Read dotspec’s own specification](specification/dotspec.system.spec-report.md).
- [Report a problem](https://github.com/dotspec-md/dotspec/issues) or [contribute to dotspec](CONTRIBUTING.md).

## License

[MIT License](LICENSE)
