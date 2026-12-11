# To-do

You have library books to return, a parcel to mail, and a dentist appointment at 14:00. Which errands fit today? The [day-planning scenario](specs/use-cases/plan-today.use-case.spec.md) ends when you have chosen what fits. If the appointment moves later, [adjust the plan](specs/use-cases/adjust-plan.use-case.spec.md).

## Run the app

From the root of the dotspec checkout, install the pinned tools and start the local Go service. The first build needs access to the Go dependencies. Use a temporary directory so you can repeat the exercise with an empty list.

```sh
mise trust
mise install
cd examples/todo/app
todo_dir=$(mktemp -d)
printf 'date,time,title\n%s,14:00,Dentist\n' "$(date +%F)" > "$todo_dir/calendar.csv"
mise exec -- go run . -port 0 -db "$todo_dir/list.sqlite" -calendar "$todo_dir/calendar.csv"
```

Open the address printed in the terminal. **Today** shows the dentist appointment and an empty plan. The calendar file is optional.

1. In **Inbox**, add **Return the library books** and **Mail the parcel**. Each takes just a title.
2. Choose **Add to Today** for the books. Under **Edit task**, move them to **Errands**. Today still shows the books. Inbox holds the parcel.
3. Change the calendar time to 15:30 and refresh Today. If you can still visit the library, leave the plan alone. Otherwise choose **Remove from Today** for the books and **Add to Today** for the parcel in Inbox. Today shows your revised plan and the books stay open in Errands.
4. Stop the service and rerun the same command. The errand you kept is still selected that day. On a later day, a selection left unfinished appears under **Suggestions**.

The [system’s domain strategy](specs/personal-task-list.system.spec.md#domain-strategy) explains why the product invests in Daily planning, tailors Task lists to remember waiting work, and reads appointments from an existing calendar.

## Would clearing completed tasks overnight work?

In the [system report](specification/personal-task-list.system.spec-report.md), open **Save and review errands**, then **Work through a list and pick up where I stopped**. Follow step 2 to **Resume a partly finished list**. Its **Derived from** link leads to the rule about who decides when to discard a task. Clearing completed groceries overnight would take away the record of what you bought and the option to reopen an item checked off by mistake. Choosing to delete the task yourself fits the rule.

The [restart refinement](specs/requirements/restart.requirement.spec.md) gives a reviewer a way to check the difference. Compare which tasks appear in each view after restarting on the same database.

## Follow up when someone owes me a reply

Try this [second feature](specs/features/follow-up.feature.spec.md) on a fresh list. Suppose you promised a guest a working sink by Friday.

1. In **Open**, add **Fix the guest sink** and **Collect keys**. You have called the plumber. Under the sink entry, expand **Wait for reply**. Enter **Plumber’s visit time** and choose today as the **Follow-up date**. Submit the form. Open now contains just the keys.
2. Open **Waiting**. The sink entry shows your expected reply, today’s date and **Follow up now**. Suppose you chase the plumber and agree to check back tomorrow. Expand **Update follow-up**, change just the date to tomorrow and submit. The same entry now reads **Upcoming**. That day is when to chase the plumber. Friday is still when you owe your guest a working sink.
3. Stop the service with Ctrl+C. In the same shell, run the last command again and open the new address. Check Waiting for the visit time and the day you agreed. If the list is empty, check that you restarted with the same database path. With the default invocation the service uses `todo.sqlite` in its working directory.
4. Try two replies. “Send a photo” means you have work to do. Choose **Resume** and look in Open for the sink. **Wait for reply** now starts with empty fields. After sending the photo, put the errand back in Waiting for **Confirmation the repair is finished**, using yesterday as the follow-up date. It immediately reads **Follow up now** and stays in Waiting.
5. This time the plumber says the repair is done and you confirm the sink works. Choose **Complete** and open **Completed**. If the leak recurs, **Reopen** returns that entry to Open. Under **Edit task**, **Delete task** removes the entry entirely.

## Follow one decision

Start in the [system report](specification/personal-task-list.system.spec-report.md) under **Goals**. Open **Help me make a realistic plan for today** and follow **Supported by** to **Decide what I can get done today**. Find the outcome **Less time deciding what still fits**. Its supporting requirement explains why removing the library books from Today leaves them open in Errands. The [appointment change](specs/use-cases/adjust-plan.use-case.spec.md) illustrates the owner making that choice.

For a different decision, suppose the plumber replies while you are out. The [return scenario](specs/use-cases/work-through-list.use-case.spec.md#i-come-back-to-a-task-waiting-for-a-reply) shows when to send a photo and when to mark the repair complete. The [follow-up rule](specs/rules/follow-up.rule.spec.md) explains what happens if there is still no reply.

## Find the governing source

Open the [Specifications index](specification/specifications.md) and choose the decision you want to change.

| Decision | Governing source |
| --- | --- |
| Which calendar dates can someone enter? | The feature delegates the set of accepted and rejected examples to a [whole Go test suite](app/follow_up_date_test.go). From `examples/todo/app`, run `go test -run "^TestFollowUpDate" .`. |
| What happens to a saved date when the local day changes across time zones? | Durability delegates this case to [the acceptance suite](tests/acceptance.py) at `verify_changed_day`. The remaining tests cover other decisions. |
| When is it time to chase a reply? | The [decision table](specs/rules/follow-up.csv) defines the cutoff. The project configuration also flags new rule CSV files for catalog review. |
| What happens when I rename one of two identically titled errands? | The [`rename` predicate](specs/concepts/rename.als) defines the change by identity. The same file includes a bounded check for preservation of other titles. |
| Which actions and fields does the browser submit? | The [HTML form template](app/list.html) is the contract. The interface separately names the external provision governing the redirect after submission. |

The [repair diagram](specs/concepts/repair.md) illustrates how the owner resumes a task after a reply. The [restart requirement](specs/requirements/restart.requirement.spec.md) gives another relationship to executable code. Its promise lives in Markdown and its acceptance test checks the running service.

## Verify the example

From the root of the dotspec checkout, run the acceptance test by itself or run the full example gate.

```sh
mise exec -- python -I examples/todo/tests/acceptance.py
mise run example-check
```

The acceptance test builds the app, submits its HTML forms and starts a second process on the same disposable database. It checks the entry identities and visible details in each view, including the expected reply and chosen follow-up day. The [coverage inventory (dotspec checkout)](COVERAGE.md) gives cases to try against each authored specification and identifies concerns left for a larger system.

To follow the specifications with an installed CLI, run `dotspec docs job` from any directory and open the worked job listed there. To inspect your edits in the checkout, run `mise run generate` from its root, then open [the generated specification](specification/personal-task-list.system.spec-report.md) and follow the relationships from the edited subject’s report.

## Try the workflow with a participant

Ask, “Tell me about the last day when you planned three things and only had time for one. How did you choose, and what happened to the other two?” Let the person describe what actually happened. Ask what changed, what they consulted and how they remembered the tasks they left for later.

Then invite them to try the books, parcel and dentist example. Change the appointment time while they are planning. Ask what they would keep or drop, and where they expect to find the other task tomorrow. With their consent, record their words and where they had to stop and work something out. Compare that observation with the [proposed planning outcome](specs/jobs/plan-my-day.job.spec.md#less-time-deciding-what-still-fits). The form test checks what the app saves. The interview and exercise investigate whether the owner can make the choice more easily.

For the first-time planning pilot, keyboard and screen-reader journeys, and the browser timing benchmark, see the [quality walkthroughs](tests/quality-walkthrough.md).
