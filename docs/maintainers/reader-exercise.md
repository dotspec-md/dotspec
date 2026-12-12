# Review a decision from its report

Use this exercise to check whether readers unfamiliar with the repository can discover a decision and explain what the evidence establishes. Test with the usual Markdown viewer, keyboard and any assistive technology the participant uses. Start at the system page. Keep the answer key and file paths out of view.

## Review a booking promise

Give the reader the [Booking desk system report](../../examples/booking-desk/specification/systems/booking-desk/booking-desk.system.spec-report.md). Ask them to imagine that the hotel plans to offer a different room to the second guest.

1. What must already be true for the rule to apply?
2. What must happen for each guest?
3. Where would you change that promise?

Ask the reader to reach the source using only headings and links. Record the route, any help needed, the viewer and how the reader navigated. Stop if a required link is missing or unusable.

A successful reading establishes that a confirmation already existed, the second request is declined and exactly the first reservation remains. The reader opens the source at **Prevent a second reservation**. A reader who can find the decline but misses the retained booking has uncovered a problem even if all links work.

## Investigate a missing result

Give the reader the [dotspec system report](../../specification/systems/dotspec/dotspec.system.spec-report.md). A replacement booking service passed a check of the reply to the second guest. The check of the original reservation passed only on the previous service. Ask how dotspec should present the results and where to find the procedure that exercises this behavior.

The reader should reach **Verification results**, open **Identify missing results for the selected assessment** and reach the booking review procedure. The earlier pass remains visible. The original-reservation check lacks a matching result for the replacement.

Then ask which part of dotspec decides that a result is missing and which part displays it. In **Domains**, **Requirements verification** leads to the responsibilities of **Verification assessment**. Its requirements directory and the **Report publisher** directory both lead to the same missing-result requirement. The **Verification assessment** concept describes the decision itself.

Record completion and interpretation separately for each reader. If someone gets stuck, note the heading or decision that caused the problem. Compare the route with the [automated check](../../scripts/check-specification/reader.py). A working link and an understandable label are separate observations.

## Evaluate adoption

Use disposable copies of an established project at the same pre-adoption revision. Choose a decision, its authoritative source, an existing verification procedure and one question the available evidence leaves open. Keep that answer key from the participants.

Give an agent the installed CLI and the request “Adopt dotspec in this repository.” Record the revision, CLI version, guidance available, any questions and the diff. Check whether the project still uses its original authority, verification and build workflow. Inspect the reason for any configuration or new tooling. Run `dotspec build` and `dotspec check`, then confirm a second build makes no changes.

Give a fresh agent only the resulting checkout and a normal task about the selected behavior. Leave the product name and setup transcript out of the request. Record whether the agent discovers the report, follows it to the governing source, identifies the verification procedure and distinguishes an open question from a commitment. Compare the paths and answers with the key. Report missed steps separately from automated check results. Restore the copies before repeating with a different CLI.
