---
generated_by: dotspec
type: use-case-spec-report
source: "../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#locate-an-executable-specification"
---
[dotspec](<../dotspec.system.spec-report.md>) › [Use cases](<../dotspec.system.spec-report.md#use-cases>)

# Locate an executable specification

## Goal

Find the exact executable case or suite that governs the behavior being changed.

## Primary actor

[Implementer](<../dotspec.system.spec-report.md#implementer>).

## Trigger

The booking team maintains its cancellation decisions in executable scenarios.

## Preconditions

The project declares a native source for the behavior.

## Main success scenario

<!-- dotspec-doc {"type":"scenario-spec-report","documents":"../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#main-success-scenario"} -->

1. The implementer opens the linked requirements on the relevant feature.
2. The report identifies the [named declaration](<../requirements/identify-the-governing-source-of-a-decision.requirement.spec-report.md>) and links to its native source.
3. The implementer follows the link and reads the scenario for a confirmed reservation.
4. The implementer uses the [incoming references](<../requirements/find-direct-references-to-a-source.requirement.spec-report.md>) to verify which subject declares the suite.

## Extensions

[The declaration covers a suite](<#the-declaration-covers-a-suite>) · [The case has moved](<#the-case-has-moved>) · [The script is only a check](<#the-script-is-only-a-check>)

### The declaration covers a suite

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#the-declaration-covers-a-suite"} -->

#### Handling

At step 3, the implementer finds the case within the suite and checks neighboring cases for different conditions. Continue at step 4.

### The case has moved

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#the-case-has-moved"} -->

#### Handling

At step 3, the implementer checks the referring source and reports the [unresolved address](<../requirements/resolve-references-to-files-and-definitions.requirement.spec-report.md>) for correction.

### The script is only a check

<!-- dotspec-doc {"type":"use-case-extension-spec-report","documents":"../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#the-script-is-only-a-check"} -->

#### Handling

At step 2, the script appears under Verification. The implementer [finds the governing requirement](<find-requirement.use-case.spec-report.md>) before treating any expectation in the script as binding.

## Success guarantees

The implementer opens the governing case or suite and can identify the subject that declares it.

## Minimal guarantees

The declaration remains distinguishable from a test used only to check an implementation.

## System boundary

The dotspec reports and source inventory. The implementer opens the native definition in its own format.

## Goal level

User task (sea level).

## Sequence

Representative. An implementer can also start with a scenario in the native suite and look up the declaring feature in the inventory.

## Supports

[Less time finding the governing source](<../jobs/work-out-which-behavior-to-implement.job.spec-report.md#less-time-finding-the-governing-source>).

## Authority

The [declaration’s role](<../requirements/distinguish-governing-sources-from-contextual-references.requirement.spec-report.md>) identifies authority. The team uses the native tool to execute the suite.

## Related specifications

**Feature**

- [Specification catalog](<../features/specification-catalog.feature.spec-report.md>)

---

[View source](<../../../../specs/use-cases/locate-executable-specification.use-case.spec.md#locate-an-executable-specification>)
