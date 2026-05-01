# Feature Specification: Programmatic Chess Library

**Feature Branch**: `001-create-chess-library`  
**Created**: 2026-05-01  
**Status**: Complete  
**Input**: User description: "in ajedrez4-common, create a library that abstracts games of chess. It should be possible to play games programatically. This library will be used later by a server and a client (different repos. The current repo only contains the library)"

## Clarifications

### Session 2026-05-01

- Q: What should be the canonical move command format for programmatic play? → A: UCI coordinate notation as canonical move command.
- Q: What should be the canonical state export/import format? → A: FEN for state export/import.
- Q: How should threefold repetition and 50-move rule draws be handled in v1? → A: Claim-based draws with explicit claim API.
- Q: Should the API use mutable or immutable state transitions? → A: Immutable state transitions with input state + command -> new state.
- Q: What concurrency model should the library support? → A: Thread-safe immutable snapshots; no shared mutable state.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Play Legal Moves Programmatically (Priority: P1)

As an application developer, I can create a chess match instance and submit moves in sequence so that I can run a complete legal game without a user interface.

**Why this priority**: This is the core product value. Without legal move execution, the library cannot be consumed by any client or server.

**Independent Test**: Can be fully tested by creating a new game, submitting a known legal opening sequence, and verifying board state and side-to-move after each move.

**Acceptance Scenarios**:

1. **Given** a new standard game, **When** I submit a legal opening move, **Then** the move is accepted and I receive a new game state.
2. **Given** a game after several legal moves, **When** I request the current game state, **Then** I receive the complete authoritative state for continuing play.
3. **Given** a game state and a proposed move, **When** I submit the move command, **Then** I receive a new game state and the original state is not modified.

---

### User Story 2 - Enforce Rules and Return Outcomes (Priority: P2)

As an application developer, I can receive clear rule-enforcement responses and game outcomes so that calling applications can trust the library as the single source of chess correctness.

**Why this priority**: Rule enforcement prevents invalid gameplay and is required for reliable integration in distributed systems.

**Independent Test**: Can be fully tested by attempting invalid actions (illegal piece movement, moving out of turn, moving in finished game) and by executing known checkmate/stalemate sequences.

**Acceptance Scenarios**:

1. **Given** a game in progress, **When** I submit an illegal move, **Then** the library rejects the move and returns the reason without mutating state.
2. **Given** a game that reaches checkmate, **When** I query game status, **Then** the status is finished with the correct winner.
3. **Given** a game that reaches stalemate, **When** I query game status, **Then** the status is finished as a draw.
4. **Given** a game state eligible for threefold repetition or 50-move rule draw, **When** I submit an explicit draw claim, **Then** the library validates and finalizes the draw if eligible.

---

### User Story 3 - Export and Restore Match State (Priority: P3)

As an application developer, I can export current match state and restore it later so that external systems can persist, transmit, and resume games.

**Why this priority**: This enables future server/client repositories to coordinate game continuity without embedding chess logic.

**Independent Test**: Can be fully tested by exporting a mid-game state, restoring it into a new game instance, and verifying equivalent valid next-move behavior and status.

**Acceptance Scenarios**:

1. **Given** a game in progress, **When** I export its state and restore it, **Then** the restored game is equivalent for legal move continuation and status evaluation.
2. **Given** malformed or inconsistent imported state, **When** I attempt restore, **Then** the operation fails with a clear validation error.

### Edge Cases

- Attempting a move after the game is already finished.
- Attempting to move a piece from an empty square.
- Attempting to move a piece that belongs to the other side.
- Attempting castling when castling rights are no longer valid.
- Attempting en passant outside its valid move window.
- Attempting pawn promotion without a valid promotion piece choice.
- Importing a state that represents an impossible board configuration.
- Attempting a draw claim when the current position is not eligible under threefold repetition or 50-move rule.

## Requirements *(mandatory)*

### Functional Requirements

- **FR-001**: System MUST allow callers to create a new chess game in the standard initial position.
- **FR-002**: System MUST allow callers to submit moves programmatically and evaluate each move against chess rules.
- **FR-003**: System MUST reject invalid moves and return explicit rejection reasons without mutating game state.
- **FR-004**: System MUST maintain and expose authoritative game state including board layout, side-to-move, and game status.
- **FR-005**: System MUST detect and report end-of-game conditions including checkmate, stalemate, and draw outcomes.
- **FR-006**: System MUST support state export using canonical FEN format suitable for persistence and transmission.
- **FR-007**: System MUST support restoring game state from FEN and validate state consistency before accepting it.
- **FR-008**: System MUST provide deterministic behavior for identical input sequences.
- **FR-009**: System MUST expose domain-level errors suitable for integration by external client and server repositories.
- **FR-010**: System MUST preserve rule completeness for standard chess move legality, including special moves.
- **FR-011**: System MUST accept move commands using canonical UCI coordinate notation (e.g., `e2e4`, `e7e8q`) for deterministic interoperability.
- **FR-012**: System MUST expose the current position as canonical FEN on demand, consistent with internal board state.
- **FR-013**: System MUST support explicit draw-claim commands for threefold repetition and 50-move rule, accepting claims only when eligibility is satisfied.
- **FR-014**: System MUST use immutable state transitions: all operations accept current state as input and return new state without modifying inputs.
- **FR-015**: System MUST be thread-safe: multiple goroutines can independently operate on different game state snapshots without race conditions or shared mutable state.
- **FR-016**: System MUST allow callers to resign, which immediately ends the game with the opponent declared as winner.

### Constitution Alignment *(mandatory)*

- **CA-001 (Domain Integrity)**: All gameplay behaviors described here are defined as chess-domain outcomes and do not depend on transport, UI, or storage context.
- **CA-002 (Clean Architecture)**: The feature scope requires strict separation between game-domain behavior and external integrations that will consume it.
- **CA-003 (Test-First Evidence)**: Each user story includes independently testable behavior and fail-first acceptance validation paths.
- **CA-004 (Contract Compatibility)**: Export/restore behavior and domain errors are defined as stable integration-facing contracts for future repositories.
- **CA-005 (Operational Quality)**: Rule outcomes and invalid-action responses are explicitly defined to support observability and robust integration troubleshooting.

### Key Entities *(include if feature involves data)*

- **Game**: Aggregate root representing one chess match; includes identifier, status, active side, and lifecycle state.
- **Board State**: Snapshot of all squares and pieces, plus rights and counters required for full rule validation and FEN round-trip.
- **Move Command**: Caller request represented in canonical UCI coordinate notation, including optional promotion suffix when required.
- **Move Result**: Outcome of a submitted move, including acceptance/rejection, reason, and resulting status transition.
- **Game State Snapshot**: Immutable snapshot of game, suitable for input to subsequent operations or external transmission.
- **Game Outcome**: Finalized result information (winner or draw reason) once a game is complete.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: Developers can complete a full legal game flow programmatically (start, move sequence, finish) with 100% successful execution in acceptance test scenarios.
- **SC-002**: In a curated invalid-move suite, at least 95% of invalid submissions are rejected with the correct reason and no unintended state change.
- **SC-003**: In export/restore validation scenarios, 100% of restored matches preserve equivalent legal next-move behavior and outcome status.
- **SC-004**: At least 90% of integration test consumers (future client/server adapters) can consume library errors and game states without custom rule reimplementation.
- **SC-005**: Two games are equal iff they have identical ID, identical current board state (FEN-equivalent), and identical move history (same sequence of accepted moves).

## Assumptions

- Standard chess rules are in scope for version 1, including special moves and standard end conditions.
- Variants (Chess960, custom boards, non-standard pieces) are out of scope for this feature.
- Authentication, networking, and user identity concerns are out of scope for this repository and will be handled in future client/server repositories.
- Callers can provide validly formatted move requests and can handle explicit rejection reasons.
- Persistent storage implementation is out of scope; this feature only defines deterministic export/restore behavior.
- Thread-safety is achieved via immutable snapshots; no internal locks or mutexes. Each game state snapshot is independently valid for concurrent operations.
