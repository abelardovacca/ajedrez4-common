<!--
Sync Impact Report
- Version change: template-placeholder -> 1.0.0
- Modified principles:
	- placeholder principle 1 -> I. Domain Integrity First
	- placeholder principle 2 -> II. Clean Architecture Boundaries
	- placeholder principle 3 -> III. Test-First Delivery (NON-NEGOTIABLE)
	- placeholder principle 4 -> IV. Contract-Driven Client-Server Compatibility
	- placeholder principle 5 -> V. Operational Quality and Simplicity
- Added sections:
	- Technical Standards
	- Delivery Workflow and Quality Gates
- Removed sections: None
- Templates requiring updates:
	- .specify/templates/plan-template.md: ✅ updated
	- .specify/templates/spec-template.md: ✅ updated
	- .specify/templates/tasks-template.md: ✅ updated
	- .specify/templates/commands/*.md: ✅ no files present; no updates required
- Follow-up TODOs: None
-->

# Ajedrez4 Common Constitution

## Core Principles

### I. Domain Integrity First
All game rules, match state transitions, and move validation MUST be defined from
the chess domain model before transport, UI, or persistence concerns. Every change
to gameplay behavior MUST include explicit domain invariants and rule coverage.
Rationale: Chess correctness is the product's core value and cannot depend on
framework behavior.

### II. Clean Architecture Boundaries
All components MUST follow Clean Architecture: domain at the center, use cases in
application layer, interface adapters for external systems, and infrastructure at
the edges. Dependencies MUST point inward only. Transport protocols, database
drivers, and framework code MUST be isolated behind ports/adapters.
Rationale: This keeps chess logic stable, testable, and reusable across client,
server, and shared modules.

### III. Test-First Delivery (NON-NEGOTIABLE)
Implementation MUST follow a test-first workflow for all behavior changes:
failing test first, minimal code to pass, then refactor. Unit tests MUST cover
domain rules and use cases; contract tests MUST cover public client-server APIs;
integration tests MUST cover key end-to-end move flows.
Rationale: Test-first discipline prevents silent rule regressions and enforces
confidence in a distributed architecture.

### IV. Contract-Driven Client-Server Compatibility
All client-server communication MUST be defined by explicit versioned contracts.
Any contract change MUST include backward-compatibility analysis, migration path,
and updated contract tests on both producer and consumer sides. Breaking protocol
changes MUST trigger a major version increment.
Rationale: Stable contracts allow independent evolution of client and server
without gameplay outages.

### V. Operational Quality and Simplicity
Services MUST emit structured logs with match identifiers and request correlation
fields. New dependencies or abstractions MUST be justified with clear value and
kept minimal. Performance-sensitive game paths MUST have measurable targets and
validation evidence.
Rationale: Operability and restrained complexity are required for a responsive,
maintainable multiplayer chess platform.

## Technical Standards

- Language: Go MUST be used for core and service-side implementation.
- Architecture: Packages MUST be organized to preserve clean boundary direction and
	avoid domain imports from infrastructure packages.
- API contracts: Schemas and wire formats MUST be explicit, reviewed, and versioned.
- Error model: Public interfaces MUST return explicit domain-meaningful errors.
- Concurrency: Shared mutable state MUST be protected by design (ownership,
	immutability, or synchronization), and race-sensitive code MUST be tested.

## Delivery Workflow and Quality Gates

- Every specification and plan MUST document constitutional alignment before coding.
- Pull requests MUST include evidence for unit, contract, and integration testing
	relevant to scope.
- Reviewers MUST reject changes that violate clean boundaries, omit rule tests, or
	introduce undocumented contract changes.
- Releases MUST include a compatibility note when network contracts are affected.

## Governance
<!-- Example: Constitution supersedes all other practices; Amendments require documentation, approval, migration plan -->

This constitution supersedes local conventions when conflicts arise.

Amendment process:
1. Propose changes through a documented pull request citing impacted principles.
2. Obtain approval from maintainers responsible for domain logic and networking.
3. Update dependent templates and guidance in the same change.

Versioning policy:
- MAJOR: Removal or incompatible redefinition of principles or governance.
- MINOR: New principle/section or materially expanded mandatory guidance.
- PATCH: Clarifications, wording improvements, typo fixes, and non-semantic edits.

Compliance review expectations:
- Constitution checks are required at planning time and before merge.
- Non-compliant changes MUST include explicit exception rationale and mitigation.
- Periodic reviews SHOULD be executed at least once per release cycle.

**Version**: 1.0.0 | **Ratified**: 2026-05-01 | **Last Amended**: 2026-05-01
<!-- Example: Version: 2.1.1 | Ratified: 2025-06-13 | Last Amended: 2025-07-16 -->
