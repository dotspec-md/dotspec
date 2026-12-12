# Describe architecture and components

Give each part a responsibility a reviewer can recognize in a scenario. Start with one interaction that crosses a boundary, such as opening Today with a calendar configured.

## Decide what deserves a separate specification

Use a [subsystem](../specifications/systems.md) when a part needs its own system boundary, stakeholders or goals. Use a [component](../specifications/components.md) to describe a responsibility within a larger design. A package directory alone is a poor reason to create either.

- **Part of** names the immediate parent. A component can belong to a system or another component. A subsystem belongs to a system.
- **Responsibilities** explains what the part decides or maintains. The Daily planner chooses the reason for each suggestion.
- **Interacts with** identifies collaborators. Explain what passes between them.
- **Implementation** points readers to the code that carries out the work.

## Read the result as a maintainer

Open [Architecture](../../../examples/todo/specification/systems/personal-task-list/personal-task-list.system.spec-report.md#architecture). If a calendar file has a bad record, which component reads it? If Today suggests the same task twice, which component decides placement? Follow the Appointment reader and Daily planner links and check that each answer is clear. [Describe a contract](specify-interfaces.md) when the answer depends on an exchange.
