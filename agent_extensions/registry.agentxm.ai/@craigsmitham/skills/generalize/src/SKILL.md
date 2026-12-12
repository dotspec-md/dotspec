---
name: generalize
description: Generalize a codebase or a specified part to support a broader, coherent family of cases.
disable-model-invocation: true
---

Start with an intended case that is hard to express in the requested scope.
Identify the assumption that gets in its way and the behavior it shares
with the cases already supported.

For opportunity questions, assess candidates and their tradeoffs without
implementing them. For change requests, carry the requested outcome through
implementation and verification within the authorized scope.

Use whichever questions help identify a worthwhile generalization.

- Where does a caller translate its inputs into another case's vocabulary just to use the same operation?
- Which assumption makes an intended case awkward or impossible to express?
- What must hold across those cases, and which decisions belong to each caller?

Keep case-specific policy in its owning integrations. Shared use alone
does not establish coherent commonality. Build on suitable existing
capabilities, adding only the generality justified by the intended cases.

Weigh the work a generalization would save against any new choices or
obligations callers would inherit. If the evidence favors keeping the
cases separate, say why.

When making a change, exercise an existing case and the intended variation
through their normal entry points. Check that existing callers retain the
behavior they rely on and that the new case can express its own inputs
and policy.
