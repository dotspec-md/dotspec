# Review a proposed change

Ask the author to show what the same person would see before and after the change. Check the proposal against a boundary case where two requirements apply together.

## A proposal to restore the last screen

On Thursday an owner records a reply to check on Friday. The app shows **Upcoming**. After a restart on Friday, restoring the screen exactly would still show **Upcoming**.

Read the [recovery requirement](../../../examples/todo/specs/requirements/restart.requirement.spec.md) alongside the [follow-up requirement](../../../examples/todo/specs/requirements/follow-up.requirement.spec.md). The saved date must survive. The status must reflect Friday.

## What to look for in the diff

- Does the changed source settle what is stored and what is calculated on return?
- Do the feature and links still take readers to that decision?
- Does the procedure advance the local day? Restarting on Thursday would miss the defect.
- Was the report regenerated from the proposed sources? Can you separate changes in meaning from changes in presentation?

A useful review comment names the case, the conflicting passage and the expected result. For this proposal, ask for a Friday check that shows **Follow up now** with the original reply and date intact.
