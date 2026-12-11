# Domains

A domain names work people recognize. In To-do, **Commitment follow-up** covers deciding which replies need attention. The system’s Waiting view surfaces the replies due today. Task service records which response is expected and when to check for it. Both responsibilities use the same [domain definition](../../../examples/todo/specs/domains/commitment-follow-up.domain.spec.md).

## Define a domain

Run `dotspec new domain commitment-follow-up`. Name the business activity in the title and explain its scope in the opening paragraph. Add an optional **Glossary** with a level-three heading and definition for each term whose local meaning matters. Other specs can cite the domain or a particular term using an ordinary Markdown link.

A system records its own assessment under **Domain strategy**. Two systems can share a definition and assign it different roles. On a system, subsystem or component, describe the work it actually does under **Domain responsibilities** and link the relevant words to the domain file. Directory placement and parentage do not assign a role. [Assess a business domain](systems.md#assess-a-business-domain) · [Describe a component’s work](components.md#describe-work-in-a-business-domain)

## Format reference

| Part | Format |
| --- | --- |
| Default file path | `specs/domains/<slug>.domain.spec.md` |
| Required frontmatter | `type: domain-spec` |
| Optional frontmatter keys | `id`, `specifications`, `verification` |
| Title | One nonempty level-one heading before the sections |
| Level-two headings from `dotspec new domain` |  |
| Other recognized level-two headings | `Adopts`, `Authority`, `Derived from`, `Evidence`, `Glossary`, `Open questions`, `Related specifications`, `Relies on`, `Supports` |

All level-two headings are optional for parsing. Run `dotspec check` for advice about missing content.
