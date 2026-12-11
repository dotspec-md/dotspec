# Rules

A rule states what counts, what is allowed, or what must happen in a particular situation. Often called a *business rule*, it governs the decision however people or software carry out the work.

On a personal task list, a rule can say that a reply is due for follow-up when the chosen day arrives. The person can use the same rule with a paper list. A separate requirement says which replies the app must show. [Check for a reply from the chosen follow-up day onward](../../../examples/todo/specs/rules/follow-up.rule.spec.md) · [Review a task that is waiting for a reply](../../../examples/todo/specs/requirements/follow-up.requirement.spec.md).

Suppose Finance requires independent approval before a refund above USD 500 can be paid. Would the same decision apply if staff issued refunds by hand? Yes. The policy still requires someone other than the requester to approve the refund. The source of the constraint helps distinguish a rule from a physical limit or an engineering decision. [Meyer, *Handbook of Requirements and Business Analysis* (2022), §1.7.2](https://doi.org/10.1007/978-3-031-06739-6).

## What does the rule let someone decide?

A **behavioral rule** governs conduct. Paying a USD 600 refund with only the requester’s approval would breach the finance rule. A **definitional rule** states what necessarily holds under the business’s definitions. One use is to decide which cases count. Suppose a club defines a qualifying visit as one the member completed during the membership year. When membership renews on January 1, a visit booked in December and completed in January counts toward the new year. If the club credits the visit to December, the member’s conduct is perfectly in order. The error is in the club’s count.

In dotspec, either decision can warrant its own rule spec when people need to cite or change it independently. A glossary entry can explain what the club means by *visit*. The renewal rule owns the decision about which visits count. SBVR distinguishes behavioral and definitional rules. ISO/IEC/IEEE 29148 also recognizes judgment criteria and formulas as operational rules. [SBVR 1.5, §§17.1.2 and 18.1.2](https://www.omg.org/spec/SBVR/1.5/PDF) · [ISO/IEC/IEEE 29148:2018, §9.3.11](https://www.iso.org/standard/72089.html).

## How does the rule reach the software?

The policy owner can change the refund threshold. The product team can change how an approver records a decision. Those changes affect different specifications.

| Subject | What it contributes |
| --- | --- |
| Rule | Establishes which refunds require independent approval and when it is due. Its authority might be a finance policy, a recorded decision, or a binding external provision. |
| Requirement | Commits the payment service to hold a refund while approval required by the rule is outstanding. Its criterion says how to tell whether the service kept that commitment. |
| Use case | Describes how an approver reviews a request and what happens if they decline it. The scenario can cite the same rule wherever the decision arises. [Refund review paths](use-cases.md#explore-what-can-change-the-outcome). |

A team could meet the policy through a manual review. Holding a payment in software is an additional product decision. Keeping one rule to cite makes it possible to review the consequences of a threshold change across every workflow that uses it. This follows the Business Rules Group’s principle of rule independence and the distinction ISO makes between business policies and the system requirements that address them. [Business Rules Manifesto, v2.0, arts. 2.2–2.3 and 4.5–4.6](https://www.businessrulesgroup.org/brmanifesto/BRManifesto.pdf) · [ISO/IEC/IEEE 29148:2018, §9.4.11](https://www.iso.org/standard/72089.html).

## Write a rule

From the project directory, run `dotspec new rule refund-approval`, choosing a slug for your decision. Open the path it prints.

### Establish the authority and rationale

Under **Authority**, identify who decided the policy and where to find it. Under **Rationale**, explain why Finance wants a second person to review a refund. Confirm with the policy owner whether independence from the requester is enough or a particular role must approve.

### State one decision

Write the condition and its consequence under **Statement**. For example, “A refund above USD 500 may be paid only after someone other than the requester approves it.” A payment-service requirement can cite this rule when it specifies how the software holds an unapproved payment. [Ross, *RuleSpeak Sentence Forms*, “Allowing something conditionally”](https://www.rulespeak.com/en/RuleSpeak%20Sentence%20Forms%20v2-2-3.pdf)

### Try the boundaries and exceptions

Under **Applies to**, identify the transactions the threshold covers. Ask the policy owner to decide three cases involving a refund of exactly USD 500, a refund of USD 500.01 approved by the requester, and an urgent refund with a waiver. Record a confirmed waiver under **Exceptions**. From the project root, run `dotspec check` and compare those decisions with what a reader concludes from the rule.

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/rules/<slug>.rule.spec.md` |
| Required frontmatter | `type: rule-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new rule` | `Statement`, `Applies to`, `Rationale`, `Authority`, `Exceptions`, `Related specifications` |
| Other recognized level-two headings | `Adopts`, `Derived from`, `Evidence`, `Open questions`, `Refines`, `Relies on`, `Specification system`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
