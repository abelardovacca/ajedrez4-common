# Implementation Plan: Programmatic Chess Library

**Branch**: `001-create-chess-library` | **Date**: 2026-05-01 | **Spec**: [spec.md](spec.md)
**Input**: Feature specification from `/specs/001-create-chess-library/spec.md`

**Note**: This template is filled in by the `/speckit.plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Implement a programmatic chess library in Go supporting legal move validation, state management, and game outcome detection. The library uses immutable state transitions (input state + command → new state), UCI coordinate notation for move representation, FEN for state serialization, and claim-based draw rules for threefold repetition and 50-move rule. The design must be thread-safe via immutable snapshots with no shared mutable state, enabling independent concurrent operations suitable for integration with future server and client repositories.

## Technical Context

**Language/Version**: Go 1.23+  
**Primary Dependencies**: None (pure domain library; no external chess engine required)  
**Storage**: N/A (library provides in-memory state and FEN-based serialization; callers manage persistence)  
**Testing**: go test strategy: unit (move validation, rule enforcement), contract (FEN import/export, move notation), integration (full game flows)  
**Target Platform**: Cross-platform Go module; consumable by standard Go servers, CLIs, and client integrations  
**Project Type**: Shared domain library (ajedrez4-common); consumed by separate server and client repositories  
**Performance Goals**: Deterministic move validation (<1ms typical move evaluation); no latency SLA beyond determinism requirement  
**Constraints**: Standard chess rules only; thread-safe via immutable snapshots (no internal mutexes); deterministic export/restore equivalence required  
**Scale/Scope**: Full standard chess rule set (all special moves: castling, en passant, pawn promotion, checks, checkmate, stalemate, 50-move, threefold repetition)

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

✅ **Domain Integrity**: Chess rules and invariants (move legality, board state transitions, checkmate/stalemate/draw detection) are defined in domain layer without framework or storage coupling. All rule behaviors are testable in isolation.

✅ **Clean Architecture**: Design follows inward-pointing dependency flow: domain (rules/entities) → application (use cases/game operations) → adapters (FEN/UCI translation, caller interfaces) → infrastructure. No domain code imports from adapters or infrastructure.

✅ **Test-First Delivery**: All user stories include independently testable acceptance scenarios with fail-first paths. Unit tests cover move validation rules; contract tests cover FEN/UCI round-trip and import validation; integration tests cover full game flows. Test-first discipline is enforced via constitutional requirement.

✅ **Contract Compatibility**: Explicit versioned contracts for FEN format and UCI notation support. Move notation and state serialization are deterministic and stable for client-server handoff. Draw claim API is explicit and testable.

✅ **Operational Quality**: Domain errors are explicit and meaningful (invalid move reason, FEN parse error, draw eligibility reason) suitable for integration troubleshooting. Immutable snapshot design eliminates race conditions and simplifies observability for distributed consumers.

## Project Structure

### Documentation (this feature)

```text
specs/001-create-chess-library/
├── spec.md              # Feature specification (completed, status: Complete)
├── plan.md              # This file (implementation planning)
├── research.md          # Phase 0 output (clarifications resolved, minimal research needed)
├── data-model.md        # Phase 1 output (entity definitions and aggregates)
├── quickstart.md        # Phase 1 output (example usage and integration patterns)
├── contracts/           # Phase 1 output (public API contracts)
│   ├── game.md          # Game aggregate and public interface
│   └── move.md          # Move command and result contracts
└── checklists/
    └── requirements.md  # Quality validation (PASS)
```

### Source Code (repository root)

**Structure**: Clean Architecture with Go internal packages

```text
.
├── go.mod                          # Go module definition (github.com/ajedrez4/ajedrez4-common)
├── go.sum                          # Dependency lock
├── game.go                         # Public API entry point (Game aggregate creation)
│
├── internal/
│   ├── domain/                     # Domain layer (chess rules, no framework coupling)
│   │   ├── board.go                # Board state, position representation
│   │   ├── move.go                 # Move validation logic, special move handling
│   │   ├── rules.go                # Chess rules engine (checkmate, stalemate, draws)
│   │   └── notation.go             # Move notation parsing (UCI, FEN)
│   │
│   ├── application/                # Application layer (use cases, game orchestration)
│   │   ├── gameservice.go          # Game service (move execution, state transitions)
│   │   └── commands.go             # Game commands (submit move, claim draw)
│   │
│   └── adapters/                   # Adapters/ports for external interfaces
│       ├── fen/                    # FEN serialization/deserialization
│       │   ├── encoder.go          # FEN → game state
│       │   └── decoder.go          # Game state → FEN
│       └── errors/                 # Domain error mapping for callers
│           └── errors.go           # Explicit error types for move rejection, etc.
│
├── test/
│   ├── unit/                       # Unit tests (domain rules and validation)
│   │   ├── board_test.go
│   │   ├── move_test.go
│   │   └── rules_test.go
│   ├── contract/                   # Contract tests (FEN/UCI compatibility)
│   │   ├── fen_test.go
│   │   └── notation_test.go
│   └── integration/                # Integration tests (full game flows)
│       ├── game_flow_test.go
│       └── edge_cases_test.go
│
├── examples/                       # Example usage and quick start
│   ├── simple_game.go              # Basic game creation and move submission
│   └── state_persistence.go        # FEN export/import example
│
├── README.md                       # Library documentation and API overview
└── LICENSE                         # Apache 2.0 or appropriate license
```

**Structure Decision**: Single Go module with clean architecture layers in `internal/` to enforce boundary separation. Public API surface limited to `game.go` and error types; internal packages are not exportable. This ensures dependencies point inward only and prevents domain coupling to transport/persistence concerns in server/client consumers.

