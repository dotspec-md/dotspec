# To-do

## What comes back tomorrow?

On Monday you chose the library books for Today and took the parcel off your plan. You finished buying groceries. Two people owe you replies and your insurance renewal is due Tuesday. Which tasks will the list suggest on Tuesday morning?

From the root of the dotspec checkout, install the project tools and run the [walkthrough](tests/demo.py). It builds the app, sets the local day for each visit and uses a temporary copy of the project. The first build needs access to the Go dependencies.

```sh
mise trust
mise install
mise run build
mise exec -- python -B examples/todo/tests/demo.py --dotspec dist/dotspec
```

Open Monday’s address. Explore the lists and try to predict Tuesday’s plan before editing anything. Press Enter in the terminal, then open Tuesday’s address. The same saved list now shows a fresh day with three suggestions and an empty plan.

| Task | Monday | Tuesday |
| --- | --- | --- |
| Return library books | Chosen and left unfinished in Errands, due Friday | Suggested because it was in an earlier plan |
| Mail parcel | Removed from Today | Available in Inbox and under **Choose tasks** |
| Repair sink | Waiting for a visit time, check back Friday | Still in Waiting with an upcoming check |
| Collect keys | Waiting for a pickup time, check back Tuesday | Suggested because follow-up is due |
| Buy groceries | Completed | Still in Completed |
| Renew insurance | Due Tuesday | Suggested because it is due today |

Choose **Collect keys**. The task moves from Suggestions to My plan. Open **Waiting** to see that the pickup time is still outstanding. Return to Today and remove it from your plan. The reply is still due, so the suggestion comes back. [What needs attention today](specs/rules/attention.rule.spec.md) · [Follow up on an expected reply](specs/use-cases/review-reply.use-case.spec.md)

## Try a different planning rule

Continue the walkthrough in the terminal. Suppose you want to leave the books out of Suggestions until Friday, when they’re due. The walkthrough tries that idea in its temporary copy.

1. It changes one case in the [Today decision table](specs/rules/attention.csv) and the prose explaining it. The current planner still suggests the earlier choice. Open the printed report and follow **Verification** to the failed observation.
2. Press Enter to apply the corresponding edit to the [Daily planner](app/internal/planning/planning.go). It now suggests an earlier choice only if the task has no deadline or its deadline has arrived. The walkthrough rebuilds the app, exercises the same table through the forms and records the passing result.
3. Reopen the report. Compare the two observations in `verification-results.json`. They refer to the same revised table and different app builds. The report matches the latest build and keeps the earlier failure available for inspection.

This exercise checks the table’s cases. Before adopting a change, review the [resurfacing requirement](specs/requirements/resurface.requirement.spec.md) and try the changed behavior with someone who plans their day this way. Press Enter to discard the copy. Run the command again to start with the original example. Add `--check` to run all steps without pausing.

## Run the app

To try your own list, use these commands from the checkout root after the tool setup above. Start with a fresh database for this version. It uses a new task schema and has no migration for earlier example databases. The optional [appointment export](specs/calendar.md) now includes each appointment’s end time.

```sh
cd examples/todo/app
todo_dir=$(mktemp -d)
printf 'date,start,end,title\n%s,14:00,15:00,Dentist\n' "$(date +%F)" > "$todo_dir/calendar.csv"
mise exec -- go run . -port 0 -db "$todo_dir/list.sqlite" -calendar "$todo_dir/calendar.csv"
```

Open the address printed in the terminal. The app uses your computer’s local day. Stop it with Ctrl+C and repeat the last command in the same shell to reopen the saved list.

1. In **Inbox**, add **Mail parcel**. Under **New list**, create **Errands**. Add **Return library books** there and check **Add to Today**.
2. In **Today**, compare your choice with the dentist appointment. In the book task’s **Edit task** menu, set Friday’s deadline. Open **Upcoming** to see the date.
3. Move the appointment to 15:30–16:30 in the calendar file and refresh Today. If the library will be closed afterward, remove the books and choose the parcel under **Choose tasks**. Search for “library” to check that the books are still in Errands with their Friday deadline. [Adjust my plan when the day changes](specs/use-cases/adjust-plan.use-case.spec.md)

## How the components work together

One Go process serves the forms and one SQLite file stores the list. Follow the [system architecture](specification/systems/personal-task-list/personal-task-list.system.spec-report.md#architecture) to each component. The [domain strategy](specs/personal-task-list.system.spec.md#domain-strategy) explains the roles.

| Component | Responsibility in this system |
| --- | --- |
| [Daily planner](app/internal/planning/specs/daily-planner.component.spec.md) | **Core.** Decides which tasks to suggest and remembers what the owner chose. |
| [Task lists](app/internal/tasklists/specs/task-lists.component.spec.md) | **Supporting.** Records each task’s home, progress, deadline and outstanding reply. |
| [Appointment reader](app/internal/calendar/specs/appointment-reader.component.spec.md) | **Generic.** Reads appointments and distinguishes an empty schedule from an unavailable calendar. |
| [Task application](app/internal/application/specs/task-application.component.spec.md) | Checks submitted changes, assembles views and coordinates the transaction. |

Completing a waiting task clears its reply and daily selection in the same transaction. The handler redirects after the commit succeeds. The `verify_failed_save` scenario in the [acceptance suite](tests/acceptance.py) forces a write to fail and checks that the task, expected reply and selection survive together. [Settle a task across views](specs/personal-task-list.system.spec.md#settle-a-task-across-views)

## Follow one decision

Start in the [system report](specification/systems/personal-task-list/personal-task-list.system.spec-report.md) under **Goals**. Open **Help me make a realistic plan for today** and follow **Supported by** to **Decide what I can get done today**. Find the outcome **Less time deciding what still fits**. Follow **Choose and revise today’s tasks** to see why removing the library books from Today leaves them open in Errands.

Would clearing completed tasks overnight work? Open **Task completion**, then **Work through a list and pick up where I stopped**. Follow step 1 to **Resume a partly finished list**. Its **Derived from** link leads to the rule about who decides when to discard a task. A returning shopper needs a record of purchases and a way to reopen an item checked off by mistake. The [restart refinement](specs/requirements/restart.requirement.spec.md) gives you a way to check the difference.

## Find the governing source

Open the [Specifications index](specification/systems/personal-task-list/specifications.md) and choose the decision you want to change.

| Decision | Governing source |
| --- | --- |
| Which calendar dates can someone enter? | The feature delegates accepted and rejected examples to a [Go test suite](app/internal/tasklists/follow_up_date_test.go). From `examples/todo/app`, run `go test -run "^TestFollowUpDate" ./internal/tasklists`. |
| What happens to a saved date across time zones? | Durability delegates this case to `verify_changed_day` in the [acceptance suite](tests/acceptance.py). |
| When is it time to chase a reply? | The [follow-up table](specs/rules/follow-up.csv) defines the cutoff. The acceptance suite checks each row in Waiting and Today. |
| What happens when I rename one of two identically titled errands? | The [rename predicate](specs/concepts/rename.als) defines the change by identity. The model includes a bounded check for preservation of other titles. |
| Which actions and fields does the browser submit? | The [form template](app/internal/web/list.html) supplies them. The [return destinations](specs/return-views.csv) govern the address after an accepted change. |

## Verify the example

From the checkout root, run the acceptance suite on its own or run the full example check.

```sh
mise exec -- python -I examples/todo/tests/acceptance.py
mise run example-check
```

The suite submits forms against disposable databases, compares the results with the decision tables, inspects redirects, and restarts the process to check that saved decisions survive. The [coverage inventory (dotspec checkout)](COVERAGE.md) lists the CLI and authoring exercises.

To also check the formal rename model, use Java 21 and download the [Alloy 6.2.0 distribution JAR](https://repo.maven.apache.org/maven2/org/alloytools/org.alloytools.alloy.dist/6.2.0/org.alloytools.alloy.dist-6.2.0.jar). Pass its path to the same suite.

```sh
mise exec -- python -I examples/todo/tests/acceptance.py --alloy /path/to/org.alloytools.alloy.dist-6.2.0.jar
```

Alloy searches for a counterexample to `OtherTitlesSurvive` at scope four. The separate form test renames one of two matching tasks in the running app.

With an installed CLI, run `dotspec docs job` from any directory and open the worked planning job. After editing the example in the checkout, run `dotspec build` then `dotspec check` from `examples/todo`. Open [the generated specification](specification/systems/personal-task-list/personal-task-list.system.spec-report.md) and follow the relationships from the edited subject’s report.

## Try the workflow with a participant

Ask, “Tell me about the last day when you planned three things and only had time for one. How did you choose, and what happened to the other two?” Ask what changed, what they consulted and how they remembered tasks they left for later.

Try the books, parcel and dentist exercise. Change the appointment time while the person is planning. Ask what they would keep or drop and where they expect to find the other task tomorrow. With their consent, record their words and where they had to stop and work something out. Compare that observation with the [proposed planning outcome](specs/jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits). The form test checks what the app saves. The exercise investigates whether the choice got easier.

For first-time planning, keyboard and screen-reader journeys and the browser timing benchmark, see the [quality walkthroughs](tests/quality-walkthrough.md).
