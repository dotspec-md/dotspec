# Task-list quality walkthroughs

Use a fresh example database for each session. Run the app as described in [the example instructions](../README.md#run-the-app). Record the date, browser, operating system, and any assistive technology used. Keep participant observations separate from the automated checks.

## First-time planning

Before the participant arrives, put “Return library books”, “Mail the parcel” and “Collect keys” in Inbox. Leave the keys open and undated. Choose the books for Today. Put the parcel in Waiting for a pickup time, due for follow-up today. Configure a local calendar with one dentist appointment from 14:00 to 15:00 today. Open Today. The books should be chosen, the parcel suggested, and the dentist listed as an appointment. The keys should be available under **Choose tasks**.

1. Ask someone using the planner for the first time, “What have you chosen to do today? What else is the list bringing to your attention? When does the appointment start and end?” Record their first answers before giving any help. Ask them to find where they could choose the keys, leaving the current plan intact.
2. Move the appointment to 15:30–16:30 in the calendar and refresh Today. Say, “The library will be closed after the dentist. You can still follow up about the parcel. What do you want to do today?” Record their intended choices before they edit.
3. Ask them to make the plan they just described and tell you when it is ready. Compare the saved selections with their stated choices, including the possibility that they leave today empty. Record mistaken selections, any corrections, and requests for help. Report individual outcomes and the number of completed trials.

## Screen reader and keyboard

Start in Inbox with “Mail parcel label” already present. Use the keyboard for the entire session. Do one run observing focus and another with a screen reader in the participant’s usual browser. Record the screen reader and version. On macOS enable keyboard navigation for all controls.

1. Add “Mail parcel”. Find its Add to Today action among the two parcels. Before activating it, identify which task will change from the focus indicator or spoken control name.
2. Open Today and identify the chosen task. Remove it from Today and establish whether anything is still chosen.
3. Return to Inbox and find both parcels. Confirm each can be chosen for Today again.
4. Add a second “Mail parcel” in Inbox. Compare the local numbers on the tasks and their controls. Choose the second task for Today and check that the first is still available.
5. Add another “Mail parcel” in Work. Search for “parcel”. Identify the matching tasks by home and, within Inbox, by number. Complete the Work task. Check the search results and Today to confirm which task changed. Record the control names heard, any lost focus, any ambiguous action, and whether help or a pointer was needed.

## Browser checks and timing

Use a local installation of Google Chrome and Go. In a disposable Python environment install Playwright with `python -m pip install playwright`, then run `python examples/todo/tests/browser_quality.py` from the repository root. The script builds the app, creates temporary databases, and uses a fresh headless Chrome profile. The keyboard check inspects accessible control names and operates the page through Tab and Enter. Record spoken output separately during the screen-reader walkthrough.

The script also repeats the [books, parcel and dentist exercise](../README.md#run-the-app) at viewport widths of 1280, 375 and 320 pixels. It checks that choosing the parcel leaves the books in Errands with their deadline. The first-time planning walkthrough asks how a participant makes that decision.

For the latency check the script seeds 200 tasks across Inbox and five named lists. There are 20 tasks in Inbox, 10 chosen for Today, five unfinished suggestions, 40 completed tasks and one appointment. It times a title-only capture and opening Today independently over loopback. Each capture is removed after the pair of measurements. Discard five warm-up pairs and report the nearest-rank 95th percentile of the next 30 for each operation. Pass `--check-budget` to enforce the two targets on the reference configuration in the [responsiveness requirement](../specs/requirements/response-time.requirement.spec.md).
