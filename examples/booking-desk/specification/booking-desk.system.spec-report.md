---
generated_by: dotspec
agent_instruction_files: ["AGENTS.md"]
type: system-spec-report
source: "../specs/booking-desk.system.spec.md#booking-desk"
---
# Booking desk

The booking desk records room reservations for a small hotel.

<details>
<summary>On this page</summary>

**Context**\
[Purpose](<#purpose>)\
[Scope](<#scope>)

**Requirements**\
[Requirements](<#requirements>)

</details>

<details>
<summary>Browse specifications</summary>

- [Specifications](<specifications.md>)

</details>

## Purpose

Guests need to know whether a room will be waiting for them.

## Scope

The front desk confirms or declines requests for a room and night. The hotel takes payment at check-in.

## Requirements

- [Prevent a second reservation](<requirements/prevent-a-second-reservation.requirement.spec-report.md>) — If a room already has a confirmed reservation for a night, the booking desk must decline a second request for that room and night and keep the original reservation.

---

[View source](<../specs/booking-desk.system.spec.md#booking-desk>)
