# Adopt dotspec in an existing project

Start with one decision a contributor needs to find. Keep the existing source of that decision and the procedure that checks it. A useful first specification can cover just one part of a running system.

## Find the project boundary

Read the repository instructions, README, existing requirements, architecture and tests. Look for an existing `dotspec.yaml` in the working directory or an ancestor. Use the existing project if it covers the work. Otherwise, start at the repository root for a product maintained as a whole. Check for existing system sources before initializing. Give each independent product its [own project](multiple-projects.md). Keep genuine subsystems in the same project when they share a publication.

For a new project, run the following in that directory, substituting the system’s name.

```sh
dotspec init "Booking desk"
```

In a Git repository, check that the new sources appear in `git status`. Discovery skips ignored, untracked files. If initialization reports an existing file, inspect it before proceeding. Reuse the team’s project or system declaration. If older sources use a different format, agree on the boundary with the team before moving anything or creating a separate project.

Describe what the system does, who relies on it and where its responsibility ends in the [system draft](../specifications/systems.md). Use the default manifest. A build system, a documentation tree or existing agent instructions can stay in place. Keep the native dotspec commands until a concrete automation need warrants integration.

## Connect an existing decision

Suppose the hotel already defines its booking policy in an acceptance scenario. [Catalog that scenario](catalog-a-specification.md) from the system or the feature it governs. Describe the decision in plain language and link to the existing [verification procedure](associate-verification-procedures.md). If a policy and a test disagree, ask the decision owner which governs before editing either. Moving authority requires an explicit team decision.

For example, if `policy.md` at the project root defines the rooms policy under **Rooms** and `test.py` checks it, add this field to the frontmatter of `specs/reservations.system.spec.md`. Keep its `type: system-spec` field.

```yaml
specifications:
  - name: Room policy
    defines: requirements
    source: ../policy.md#rooms
    verification:
      - name: Decline a second request
        source: ../test.py#test_refusal
```

For the first change after setup, capture one new obligation or link an existing requirement. Keep its source near the subject it governs in a conventional `specs/` directory. Leave unrelated decisions where they are. An agent asked for minimal setup can stop with the system description and a route to the existing source.

## Check what the next contributor will see

From the directory containing `dotspec.yaml`, run both commands.

```sh
dotspec build
dotspec check
```

Open the reported entry point. Can a teammate find the decision, its original source and the evidence needed to check it? A passing check confirms the automated checks on this specification. Run the actual verification procedure separately to establish what the software does.

Review the [agent instructions](agent-instructions.md). Existing instructions are a reason to keep the default. If the team uses a different file, make sure its readers can reach the same guidance. Ask a fresh agent about the decision without mentioning dotspec. Check which source it cites and whether it recognizes what the specification leaves open.

Review the diff for `dotspec.yaml`, the new sources, project instructions and `specification/`. Commit them together. Explain any departure from the defaults, including the concrete reason for a [configuration change](project-configuration.md). A first adoption should leave existing contracts, tests and build commands usable as before.
