# Systems

If a task disappears after a restart, has the personal task list failed? That depends on what happened to the list. A system boundary identifies the subject whose behavior the team is specifying. The environment includes the people, systems and conditions outside that boundary that affect the result.

The To-do system exists to help one person resume unfinished work on one computer. The person may stop the service between sessions. If they restart it on the same functioning database, the service owes them every entry they kept, with the details of its last acknowledged state, including any reply they were waiting for. Entries they deleted must stay absent. Loss of the database file is a different case. The person still wants their list back, but the system expressly excludes that recovery and assumes the same local storage will be available. The purpose explains why both cases matter. The scope, exclusion and assumption explain why only one falls under the restart requirement. [Personal task list](../../../examples/todo/specs/personal-task-list.system.spec.md#scope) · [Preserve tasks across restart](../../../examples/todo/specs/requirements/restart.requirement.spec.md#statement).

Bertrand Meyer distinguishes properties the project can decide from conditions the world imposes on it. dotspec lets an author record both in the system specification so a reader can see what a promise depends on. If the team undertook to restore tasks after disk loss, access to the old file would no longer suffice as an assumption for that promise. The team would have to explain where the recoverable copy comes from and what loss it can survive. Silence about disk loss would leave the question open. [Meyer, *Handbook of Requirements and Business Analysis* (2022), §§1.1.1–1.1.2, 1.7.3](https://doi.org/10.1007/978-3-031-06739-6).

## Describe a system

Start with two cases a stakeholder cares about. For the task list, restarting the service and losing its database both interrupt the owner’s work. Which case does the system promise to handle?

1. In an empty project directory, run `dotspec init "Personal task list"`, substituting your system’s name. For an existing system, edit its declaration. To create a subsystem, run `dotspec new system "Reminders" --part-of ../specs/personal-task-list.system.spec.md` from the subsystem’s directory, using the relative path to its parent.
2. State the benefit under **Purpose**. Under **Scope** and **Out of scope**, say what the owner can expect in each case. Name the role under **Stakeholders** and the intended benefit under **Goals** so other specifications can link to them.
3. Under **Assumptions**, give each premise a named heading. For the restart promise, record why the same database should be available under **Basis** and when that premise holds under **Applicability**. For a provided or required interface, link its governing contract under **Contracts**.
4. From the project root, run `dotspec check`. Ask the owner to predict what happens in both cases using only the declaration. [Worked system boundary](../../../examples/todo/specs/personal-task-list.system.spec.md#scope)

## Assess a business subdomain

Under **Subdomains**, give each area of business activity a level-three heading. Describe the work in the language of the people who do it. To assess it from this product’s perspective, write a separate line such as `**Strategic role:** Core` and explain the judgment in the following paragraph. Link a goal, job or strategy source where it helps readers understand the decision. Omit the role while the team is assessing it.

| Role | When to choose it |
| --- | --- |
| Core | Doing this work distinctively helps the product succeed. |
| Supporting | The product needs a particular way of doing this work, and its advantage lies elsewhere. |
| Generic | An established solution adequately serves this business need. |

For Personal task list, choosing which waiting errand to chase is a reason to choose the product. The system assesses **Commitment follow-up** as core. Task service contributes one part of that work. Under **Contributes to subdomains**, link a sentence about the work the system performs. The Waiting view shows which replies are due. Task service records the expected reply and follow-up day. The system report brings those distinct contributions together below the role and rationale. Give each distinct responsibility its own paragraph. A passage that explains several subdomains together can link to each. [System declaration](../../../examples/todo/specs/personal-task-list.system.spec.md#commitment-follow-up) · [Task service contribution](../../../examples/todo/app/specs/task-service.component.spec.md#contributes-to-subdomains)

The vocabulary follows strategic domain-driven design. Context Mapper similarly classifies a subdomain and lets bounded contexts reference it. In dotspec the declaring system supplies the strategic perspective and any system or component can contribute, including one in a sibling subsystem or another project. Each contributor declares its own responsibility. [Microsoft’s domain analysis](https://learn.microsoft.com/en-us/azure/architecture/microservices/model/domain-analysis) · [Context Mapper subdomains](https://contextmapper.org/docs/subdomain/)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/<name-slug>.system.spec.md` |
| Required frontmatter | `type: system-spec` |
| Optional frontmatter keys | `glossary_sources`, `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new system` | `Description`, `Purpose`, `Scope`, `Part of` |
| Other recognized level-two headings | `Adopts`, `Assumptions`, `Authority`, `Concept uses`, `Constraints`, `Contributes to subdomains`, `Derived from`, `Environment`, `Evidence`, `Glossary`, `Goals`, `Interacts with`, `Open questions`, `Out of scope`, `Overview`, `Project references`, `Provided interfaces`, `Related specifications`, `Relies on`, `Required interfaces`, `Stakeholders`, `Subdomains`, `Supports`, `Synchronizations` |
| Required for parsing | `Purpose` |

Run `dotspec check` for advice about missing content.
