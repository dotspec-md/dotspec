---
type: job-spec
---
# Work out which behavior to implement

## Job

Distinguish the results I have to deliver from the design choices I can make, and resolve uncertainties that could change my approach.

## Performer

An [implementer](../dotspec.system.spec.md#implementer) taking on a change, sometimes with help from a coding agent.

## Situation

I’m replacing the booking desk’s reservation service. An old demonstration ends when the second guest sees “Room unavailable.” The clerk expects the first reservation to survive. The existing service also suggests the nearest hotel. Which of those details does the replacement have to preserve?

## Supports

[Make the agreed behavior easy to find](../dotspec.system.spec.md#make-the-agreed-behavior-easy-to-find) and [Preserve commitments through change](../dotspec.system.spec.md#preserve-commitments-through-change).

## Steps

### Find the decision that applies

Start with the guest’s request and locate the agreement for the room, night and order of events in question. Find out whether the proposed change to the response has been accepted.

### Separate obligations from examples

Check which source settles each question. A demonstration may show one way to decline the request. The hotel’s policy determines what happens to the confirmed reservation.

### Try a different implementation

Could I use a different message or store reservations differently? Compare the results each approach would produce for both guests. Take any uncertainty that affects the choice back to the person responsible for the decision.

### Explain what must survive

Give a colleague enough information to check a replacement independently. Say which results must agree with the original, which must change and which details can vary.

## Outcomes

### Less time finding the governing source

Reduce the time between encountering a question about expected behavior and finding the decision that answers it.

#### Applies to

[Find the decision that applies](#find-the-decision-that-applies) and [Separate obligations from examples](#separate-obligations-from-examples).

### Fewer accidental constraints

Reduce the chance of carrying an incidental detail of the old implementation into the new one because I mistook it for a requirement.

#### Applies to

[Separate obligations from examples](#separate-obligations-from-examples) and [Try a different implementation](#try-a-different-implementation).

### Fewer missed obligations

Reduce the chance that someone working from my account omits a required result.

#### Applies to

[Explain what must survive](#explain-what-must-survive).

## Evidence

This replacement scenario is hypothetical. The [guide to specification sources](../../docs/cli-handbook/explanations/specification-sources.md) illustrates the distinction between a decision and an example. Ask an implementer about the last time a test, a document and the running product disagreed. What settled the question?
