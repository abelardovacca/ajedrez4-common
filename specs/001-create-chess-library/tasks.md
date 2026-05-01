# Tasks: Programmatic Chess Library (001-create-chess-library)

**Input**: Design documents from `/specs/001-create-chess-library/`  
**Feature Version**: v1.0.0  
**Status**: Phase 1 Setup & Foundational (Ready for Implementation)  
**Tests**: REQUIRED. All user stories include fail-first test tasks before implementation.  
**Organization**: Tasks grouped by user story for independent implementation and testing.

---

## Format: `[ID] [P?] [Story?] Description`

- **[P]**: Parallelizable (different files, no cross-task dependencies)
- **[Story]**: User story label (US1, US2, US3) for traceability
- **File paths**: Exact paths for each task artifact

---

## Phase 1: Setup (Project Initialization)

**Purpose**: Initialize Go module structure and establish project boundaries  
**Duration**: ~1-2 hours  
**Prerequisite**: None (start immediately)  
**Checkpoint**: Project structure complete; all package boundaries defined

- [X] T001 Create `go.mod` with module name `github.com/ajedrez4/ajedrez4-common`
- [X] T002 [P] Create project directory structure per plan.md: `internal/domain`, `internal/application`, `internal/adapters`, `test/unit`, `test/contract`, `test/integration`, `examples/`
- [X] T003 [P] Initialize Git repository and create `.gitignore` for Go artifacts
- [X] T004 Create `README.md` with library overview and integration guidance

---

## Phase 2: Foundational (Domain Layer & Shared Infrastructure)

**Purpose**: Implement core domain value objects, error types, and shared infrastructure  
**Duration**: ~4-6 hours  
**Prerequisite**: Phase 1 (Setup) complete  
**⚠️ CRITICAL**: This phase MUST complete before any user story work begins  
**Checkpoint**: Domain value objects and error handling framework ready

### Value Objects & Type Definitions

- [X] T005 [P] Implement `Color` type (White, Black, None) in `internal/domain/color.go`
- [X] T006 [P] Implement `PieceType` enum (King, Queen, Rook, Bishop, Knight, Pawn, None) in `internal/domain/piece_type.go`
- [X] T007 [P] Implement `Square` value object (file 0-7, rank 0-7) in `internal/domain/square.go`
- [X] T008 [P] Implement `Piece` value object (Color + PieceType) in `internal/domain/piece.go`
- [X] T009 Implement `BoardState` value object with squares array, castling rights, en passant, move counters in `internal/domain/board_state.go` (maps to FR-004, FR-006, FR-007)
- [X] T010 [P] Implement `Move` value object (from square, to square, optional promotion) in `internal/domain/move.go` (maps to FR-011)
- [X] T011 [P] Implement `MoveResult` value object (status, new game state, rejection reason) in `internal/domain/move_result.go` (maps to FR-003)
- [X] T012 [P] Implement `GameStatus` enum (InProgress, Checkmate, Stalemate, DrawThreefold, DrawFiftyMove, DrawInsufficientMaterial) in `internal/domain/game_status.go` (maps to FR-005)
- [X] T013 [P] Implement `GameOutcome` value object (result, winner, draw reason) in `internal/domain/game_outcome.go` (maps to FR-005)

### Error Types & Domain Exceptions

- [X] T014 [P] Implement domain error types in `internal/adapters/errors/errors.go`: `IllegalMoveError`, `OutOfTurnError`, `GameFinishedError`, `InvalidNotationError`, `InsufficientMaterialError` (maps to FR-009)
- [X] T015 [P] Implement move rejection reason type with error codes: "illegal_move", "out_of_turn", "game_finished", "invalid_notation", "path_blocked", "moving_into_check", "no_piece_on_square", "wrong_piece_color", "missing_promotion", "draw_claim_ineligible" in `internal/adapters/errors/errors.go` (maps to FR-003, FR-009)

### Test Infrastructure

- [X] T016 Create test infrastructure: directory structure in `test/unit/`, `test/contract/`, `test/integration/` with placeholder files
- [X] T017 [P] Create test helper utilities in `test/test_helpers.go` for board setup, move execution assertions
- [X] T018 [P] Create FEN test fixtures in `test/fixtures/positions.go` for standard and edge-case positions

**Checkpoint**: Foundation phase complete ✅ All user stories can now proceed in parallel

---

## Phase 3a: User Story 1 - Play Legal Moves Programmatically (Priority: P1) 🎯 MVP

**Goal**: Enable application developers to create a chess game, submit legal moves, and receive immutable updated game state  
**Maps to**: FR-001, FR-002, FR-004, FR-008, FR-011, FR-014, FR-015  
**Independent Test**: Create new game, submit known legal opening sequence (1.e4 e5 2.Nf3 Nc6), verify board state and side-to-move are correct after each move  

### Tests for User Story 1 (REQUIRED — Write these FIRST, ensure they FAIL)

- [X] T019 [P] [US1] Unit test: board representation and piece placement in `test/unit/board_representation_test.go` (test initial position, piece iteration, square access)
- [X] T020 [P] [US1] Unit test: basic move legality (pawn moves, piece moves) in `test/unit/move_legality_basic_test.go`
- [X] T021 [P] [US1] Unit test: special moves (castling, en passant validation) in `test/unit/special_moves_test.go`
- [X] T022 [P] [US1] Unit test: moving into check detection in `test/unit/moving_into_check_test.go`
- [X] T023 [P] [US1] Contract test: UCI notation parsing ("e2e4", "e7e8q", "e1g1") in `test/contract/uci_notation_parsing_test.go`
- [X] T024 [P] [US1] Contract test: move rejection with reason in `test/contract/move_rejection_test.go`
- [X] T025 [P] [US1] Integration test: complete game flow with multiple moves in `test/integration/game_flow_simple_test.go` (new game → 5 legal moves → verify board state)
- [X] T026 [P] [US1] Integration test: immutability guarantee in `test/integration/immutability_test.go` (submit move → verify original state unchanged)

### Implementation for User Story 1

- [X] T027 [P] [US1] Implement board data structure and position tracking in `internal/domain/board.go` with methods: NewBoard, PlacePiece, RemovePiece, GetPiece, GetSquares (maps to FR-004)
- [X] T028 [P] [US1] Implement move validation logic in `internal/domain/move_validator.go`: IsLegalMove, GetLegalMoves, ValidateNotation (maps to FR-002, FR-011)
- [X] T029 [P] [US1] Implement pawn move rules in `internal/domain/pawn_rules.go`: forward moves, captures, promotion, en passant setup (maps to FR-010)
- [X] T030 [P] [US1] Implement piece move rules (King, Queen, Rook, Bishop, Knight) in `internal/domain/piece_rules.go`: generate candidate moves per piece type (maps to FR-010)
- [X] T031 [P] [US1] Implement castling validation in `internal/domain/castling_validator.go`: king-side, queen-side, king/rook moved check (maps to FR-010)
- [X] T032 [P] [US1] Implement check detection in `internal/domain/check_detector.go`: IsInCheck, IsChecked, SquareAttackedBy (maps to FR-010)
- [X] T033 [US1] Implement Game aggregate root (public API entry point) in `game.go` with fields: ID, Status, Board, ActivePlayer, MoveHistory, LastMove, GameOutcome (maps to FR-001, FR-004, FR-014)
- [X] T034 [US1] Implement NewGame factory in `game.go` to create game in standard starting position (maps to FR-001)
- [X] T035 [US1] Implement SubmitMove method on Game in `game.go`: parse move notation, validate legality, return MoveResult with new Game state (maps to FR-002, FR-014)
- [X] T036 [US1] Implement immutable state transitions in `game.go`: SubmitMove returns new Game instance, original unchanged (maps to FR-014, FR-015)
- [X] T037 [US1] Implement game state accessors in `game.go`: ID(), Status(), ActivePlayer(), Board(), LastMove(), MoveHistory() (maps to FR-004)
- [X] T038 [US1] Implement deterministic move ordering (alphabetical or positional) in move validation to ensure identical sequences produce identical results (maps to FR-008)

**Checkpoint**: User Story 1 complete ✅ Can create games and submit legal moves with full immutability guarantees

---

## Phase 3b: User Story 2 - Enforce Rules and Return Outcomes (Priority: P2)

**Goal**: Provide clear rule enforcement, detect end-game conditions, and support explicit draw claims  
**Maps to**: FR-003, FR-005, FR-009, FR-010, FR-013  
**Independent Test**: Submit illegal move (check result rejection), execute checkmate sequence, verify game status; attempt draw claim when ineligible (should reject); make claim eligible then claim (should accept)  

### Tests for User Story 2 (REQUIRED — Write these FIRST, ensure they FAIL)

- [X] T039 [P] [US2] Unit test: checkmate detection in `test/unit/checkmate_detection_test.go` (fool's mate, scholar's mate, back-rank mate)
- [X] T040 [P] [US2] Unit test: stalemate detection in `test/unit/stalemate_detection_test.go` (classic stalemate positions)
- [X] T041 [P] [US2] Unit test: insufficient material detection in `test/unit/insufficient_material_test.go` (K vs K, K+B vs K, K+N vs K)
- [X] T042 [P] [US2] Unit test: threefold repetition eligibility in `test/unit/threefold_repetition_test.go` (detect when position repeated 3x)
- [X] T043 [P] [US2] Unit test: 50-move rule eligibility in `test/unit/fifty_move_rule_test.go` (detect when 50 moves without pawn or capture)
- [X] T044 [P] [US2] Contract test: illegal move rejection in `test/contract/illegal_moves_test.go` (wrong color, path blocked, moving into check, etc.)
- [X] T045 [P] [US2] Contract test: draw claim validation in `test/contract/draw_claim_test.go` (claim when not eligible → reject; claim when eligible → accept)
- [X] T046 [P] [US2] Integration test: checkmate flow in `test/integration/checkmate_flow_test.go` (execute known checkmate sequence, verify game status)
- [X] T047 [P] [US2] Integration test: stalemate flow in `test/integration/stalemate_flow_test.go` (execute stalemate position, verify game status)
- [X] T048 [P] [US2] Integration test: full rule enforcement in `test/integration/rule_enforcement_test.go` (edge cases: promotion, castling after king move, en passant window)

### Implementation for User Story 2

- [X] T049 [P] [US2] Implement checkmate detection in `internal/domain/checkmate_detector.go`: IsCheckmate (king in check + no legal moves) (maps to FR-005)
- [X] T050 [P] [US2] Implement stalemate detection in `internal/domain/stalemate_detector.go`: IsStalemate (king not in check + no legal moves) (maps to FR-005)
- [X] T051 [P] [US2] Implement insufficient material detection in `internal/domain/insufficient_material_detector.go`: K vs K, K+B vs K, K+N vs K, K+B vs K+B (same color bishops) (maps to FR-005)
- [X] T052 [P] [US2] Implement move history tracking for threefold/50-move in `internal/domain/board_state.go`: Add HalfMoveClock, FullMoveNumber, move position tracking
- [X] T053 [US2] Implement draw claim validator in `internal/domain/draw_validator.go`: IsThreefoldEligible, IsFiftyMoveEligible, ValidateDrawClaim (maps to FR-013)
- [X] T054 [US2] Implement game outcome resolver in `internal/domain/game_outcome_resolver.go`: DetermineOutcome (maps game state to Checkmate/Stalemate/Draw/InProgress) (maps to FR-005)
- [X] T055 [US2] Update Game aggregate to detect and expose game outcomes in `game.go`: GameOutcome() accessor, update Status after moves (maps to FR-005)
- [X] T056 [US2] Implement ClaimDraw method on Game in `game.go` with draw claim validation and game status update (maps to FR-013)
- [X] T057 [US2] Implement Resign method on Game in `game.go` to end game with opponent as winner (maps to FR-016)
- [X] T058 [US2] Implement move rejection reasons with detailed error codes in move submission (maps to FR-003, FR-009)
- [X] T059 [US2] Add validation for impossible board states (both kings in check, missing kings, etc.) in game operations (maps to FR-010)

**Checkpoint**: User Story 2 complete ✅ Rules enforced, outcomes detected, draw claims supported

---

## Phase 3c: User Story 3 - Export and Restore Match State (Priority: P3)

**Goal**: Enable game state persistence via FEN format and deterministic round-trip restoration  
**Maps to**: FR-006, FR-007, FR-008, FR-012  
**Independent Test**: Create game → submit moves → export FEN → create new game from FEN → verify equivalent legal moves and status  

### Tests for User Story 3 (REQUIRED — Write these FIRST, ensure they FAIL)

- [X] T060 [P] [US3] Unit test: FEN encoding in `test/unit/fen_encoder_test.go` (standard position, mid-game, special rights)
- [X] T061 [P] [US3] Unit test: FEN decoding in `test/unit/fen_decoder_test.go` (valid FEN, error cases)
- [X] T062 [P] [US3] Contract test: FEN round-trip in `test/contract/fen_roundtrip_test.go` (encode → decode → encode → compare identical)
- [X] T063 [P] [US3] Contract test: FEN validity checking in `test/contract/fen_validation_test.go` (invalid FEN rejection with reason)
- [X] T064 [P] [US3] Contract test: state equivalence after restore in `test/contract/state_equivalence_test.go` (restored game legal moves match original)
- [X] T065 [P] [US3] Integration test: export and restore complete flow in `test/integration/export_restore_flow_test.go` (game → moves → export → new game from FEN → continue playing)
- [X] T066 [P] [US3] Integration test: edge cases in export/restore in `test/integration/export_restore_edge_cases_test.go` (castling rights, en passant window, move counters)

### Implementation for User Story 3

- [X] T067 [P] [US3] Implement FEN encoder in `internal/adapters/fen/encoder.go`: BoardStateToFEN (piece placement, active color, castling, en passant, half-move clock, full-move number) (maps to FR-006, FR-012)
- [X] T068 [P] [US3] Implement FEN decoder in `internal/adapters/fen/decoder.go`: FENToBoardState with validation (maps to FR-007)
- [X] T069 [P] [US3] Implement FEN validator in `internal/adapters/fen/validator.go`: ValidateFEN (syntax, position legality, king presence, etc.) (maps to FR-007)
- [X] T070 Implement NewGameFromFEN factory in `game.go`: create Game from FEN string with validation (maps to FR-007)
- [X] T071 Implement ExportFEN method on Game in `game.go`: return current position as FEN string (maps to FR-006, FR-012)
- [X] T072 Implement FEN consistency validation in `game.go` operations: verify FEN export always matches internal board state (maps to FR-008)
- [X] T073 [P] [US3] Add en passant target square calculation in `internal/domain/en_passant.go` (determine en passant target from pawn move, None if not applicable) (maps to FR-006)
- [X] T074 [P] [US3] Add castling rights tracking in `internal/domain/castling_rights.go`: update after king/rook moves, preserve in state transitions (maps to FR-006, FR-007)
- [X] T075 [US3] Add move counter updates in move validation (half-move clock for 50-rule, full-move increment) in `internal/domain/board_state.go` (maps to FR-006, FR-007)

**Checkpoint**: User Story 3 complete ✅ FEN export/import working, state round-trip deterministic

---

## Phase 4: Polish & Cross-Cutting Concerns

**Purpose**: Integration testing, documentation, and quality improvements  
**Duration**: ~3-4 hours  
**Prerequisite**: All user stories (Phase 3a/3b/3c) complete

### Edge Case Testing & Robustness

- [X] T076 [P] Add comprehensive edge case tests in `test/unit/edge_cases_test.go`: pawn promotion, castling with intervening pieces, discovered checks, double checks
- [X] T077 [P] Add performance benchmarks in `test/benchmark/move_validation_benchmark_test.go`: measure move validation latency
- [X] T078 [P] Add comprehensive integration tests in `test/integration/complex_game_scenarios_test.go`: full realistic game flows with all features

### Documentation & Examples

- [X] T079 [P] Create quick-start example in `examples/simple_game.go`: create game, submit 5 moves, print board state
- [X] T080 [P] Create FEN persistence example in `examples/fen_persistence.go`: export/import demo
- [X] T081 [P] Create draw claim example in `examples/draw_claims.go`: demonstrate threefold and 50-move rule claiming
- [X] T082 Update `README.md` with complete API documentation, examples, and integration guidelines
- [X] T083 Add inline code documentation (godoc comments) to all public types and functions in `game.go` and public domain interfaces

### Validation & Quality Gates

- [X] T084 Run all unit tests: `go test ./test/unit/...` verify 100% pass rate
- [X] T085 Run all contract tests: `go test ./test/contract/...` verify FEN/UCI compatibility
- [X] T086 Run all integration tests: `go test ./test/integration/...` verify complete game flows
- [X] T087 Run golangci-lint for code quality (simplify, unused vars, comments, formatting)
- [X] T088 Run quickstart.md validation: execute all examples and verify output
- [X] T089 Verify thread-safety claims with `go test -race ./...` (no race condition detected)
- [X] T090 [P] Documentation review: README.md clarity, examples runnable, API contract documented

### Final Deliverables

- [X] T091 Update `specs/001-create-chess-library/quickstart.md` with verified examples from `examples/`
- [X] T092 Create CHANGELOG.md documenting v1.0.0 features and API surface
- [X] T093 Verify go.mod dependencies are minimal (chess library has zero external dependencies)
- [X] T094 Tag repository with `v1.0.0` and document release in CHANGELOG.md

**Checkpoint**: Feature complete ✅ Full test coverage, documentation, integration ready for consumption by server/client repos

---

## Dependencies & Execution Order

### Critical Path Analysis

```
Phase 1: Setup (1-2 hours) ⟹ MUST COMPLETE
    ↓
Phase 2: Foundational (4-6 hours) ⟹ MUST COMPLETE (BLOCKS all stories)
    ↓
Phase 3a, 3b, 3c can run in PARALLEL (or sequentially):
    Phase 3a: User Story 1 (8-10 hours)
    Phase 3b: User Story 2 (8-10 hours)     ← Can start after Phase 2
    Phase 3c: User Story 3 (6-8 hours)      ← Can start after Phase 2
    ↓
Phase 4: Polish (3-4 hours) ⟹ Final quality gates
```

### Suggested Execution with Single Developer (Sequential MVP Path)

1. **Phase 1** (Setup): 1-2 hours
2. **Phase 2** (Foundational): 4-6 hours  
3. **Phase 3a** (User Story 1 - MVP): 8-10 hours ← STOP HERE FOR MVP
4. Validate User Story 1 independently (can ship!)
5. **Phase 3b** (User Story 2): 8-10 hours
6. **Phase 3c** (User Story 3): 6-8 hours
7. **Phase 4** (Polish): 3-4 hours

**Total estimated effort**: ~33-40 hours for complete v1.0.0 with MVP checkpoint at 13-18 hours

### Parallel Team Strategy (if multiple developers available)

With 3 developers post-Phase 2:

- **Developer A**: Phase 3a (US1) + review
- **Developer B**: Phase 3b (US2) + review
- **Developer C**: Phase 3c (US3) + review
- **All together**: Phase 4 (Polish, integration testing)

**Reduced timeline**: ~20-25 hours total (Phase 1+2: 5-8 hours, Phase 3: 8-10 hours parallel, Phase 4: 3-4 hours)

---

## Parallel Execution Examples

### Within Phase 2 (Foundational)

All [P]-marked tasks can run in parallel:

```
Developer 1: T005, T006, T007, T008 (value objects)
Developer 2: T010, T011, T012, T013 (move/status/outcome)
Developer 3: T014, T015 (error types)
Developer 4: T016, T017, T018 (test infrastructure)
```

### Within Phase 3a (User Story 1 — Tests First)

All test [P]-marked tasks can run in parallel:

```
Developer 1: T019, T020 (move legality unit tests)
Developer 2: T023 (UCI notation contract test)
Developer 3: T025, T026 (integration tests)
Then all together: T027-T038 (implementation phase)
```

### Within Phase 3a (User Story 1 — Implementation)

All [P]-marked implementation tasks can run in parallel:

```
Developer 1: T027, T028 (board + move validation)
Developer 2: T029, T030, T031 (pawn/piece/castling rules)
Developer 3: T032 (check detection)
Developer 1: T033, T034, T035, T036, T037, T038 (Game aggregate)
```

---

## Implementation Strategy

### MVP First (Recommended for Single Developer)

1. ✅ Complete **Phase 1** (Setup)
2. ✅ Complete **Phase 2** (Foundational — CRITICAL)
3. ✅ Complete **Phase 3a** (User Story 1 — MVP)
4. 🎯 **STOP and SHIP** ← Can validate independently here
5. Continue with Phase 3b, 3c, Phase 4

**MVP Value**: Developers can create a game, submit legal moves, receive immutable state — core functionality.

### Incremental Delivery (Recommended for Team)

**Increment 1** (MVP):
- Phase 1 + 2 + 3a
- **Can create games and play legal moves**
- Deploy to dev/staging for consumption

**Increment 2**:
- Phase 3b (adds)
- **Can enforce rules, detect checkmate/stalemate, claim draws**
- Deploy to dev/staging

**Increment 3**:
- Phase 3c (adds)
- **Can export/restore games via FEN**
- Deploy to production

**Final**:
- Phase 4 (polish, performance, full documentation)

Each increment is independently functional and can be consumed by server/client repos.

---

## Task Mapping to Requirements

### Functional Requirements Coverage

| Req | Description | Tasks |
|-----|-------------|-------|
| FR-001 | Create new game in standard position | T034 |
| FR-002 | Submit moves and evaluate | T028, T035 |
| FR-003 | Reject invalid moves with reason | T058, US2 tests |
| FR-004 | Maintain authoritative game state | T009, T027, T037 |
| FR-005 | Detect end-of-game conditions | T049, T050, T051, T054, T055 |
| FR-006 | Export state as FEN | T067, T071, T073, T074, T075 |
| FR-007 | Restore from FEN with validation | T068, T069, T070 |
| FR-008 | Deterministic behavior | T038, T072, US3 tests |
| FR-009 | Expose domain-level errors | T014, T015, T058 |
| FR-010 | Rule completeness (castling, en passant, etc.) | T031, T029, T030, T059 |
| FR-011 | Accept UCI coordinate notation | T023, T028 |
| FR-012 | Expose position as FEN on demand | T071, T082 |
| FR-013 | Support explicit draw claims | T056, US2 tests |
| FR-014 | Immutable state transitions | T036 |
| FR-015 | Thread-safe immutable snapshots | T036, T089 |

### User Story Mapping

| Story | Goal | Key Tasks | Tests |
|-------|------|-----------|-------|
| **US1** (P1) | Play legal moves | T027-T038 | T019-T026 |
| **US2** (P2) | Enforce rules | T049-T059 | T039-T048 |
| **US3** (P3) | Export/restore | T067-T075 | T060-T066 |

### Entity Mapping

| Entity | Definition | Task | Used By |
|--------|-----------|------|---------|
| Game | Aggregate root, match lifecycle | T033 | US1, US2, US3 |
| BoardState | Board + rights + counters | T009 | US1, US2, US3 |
| Move | UCI notation command | T010 | US1, US2 |
| MoveResult | Move outcome | T011 | US1, US2 |
| GameStatus | Game state enum | T012 | US2 |
| GameOutcome | Final result | T013 | US2 |

---

## Success Criteria Alignment

✅ **SC-001**: Developers can complete full legal game flow  
→ Verified by T025, T026 (US1 integration tests)

✅ **SC-002**: 95%+ of invalid moves rejected with correct reason  
→ Verified by T044, T058 (US2 contract tests + error tracking)

✅ **SC-003**: 100% of restored games preserve legal next-move behavior  
→ Verified by T065, T066 (US3 integration tests, state equivalence)

✅ **SC-004**: 90%+ integration consumers consume without custom rule impl  
→ Verified by comprehensive error types (T014, T015) and contract tests

---

## Notes & Constraints

- **[P] tasks**: Different files, no cross-task dependencies → can execute in parallel
- **[Story] label**: Maps tasks to user story (US1, US2, US3) for traceability
- **Tests first**: All test tasks must be written and FAIL before implementation begins
- **Independence**: Each user story should be independently completable and deployable
- **No external deps**: Chess library has zero external dependencies (pure Go, no chess engines)
- **Immutability**: All operations return new state; originals never modified
- **Thread-safety**: Via immutable snapshots; `-race` tests verify no race conditions
- **Determinism**: Identical input sequences always produce identical results (required for persistence)

---

## Checklist for Implementation Start

- [ ] Phase 1 complete (project structure, go.mod initialized)
- [ ] Phase 2 complete (all value objects, error types, test infrastructure ready)
- [ ] Read all specification documents (spec.md, plan.md, data-model.md, contracts/game.md)
- [ ] Review test-first strategy and accept fail-first discipline
- [ ] Commit after each task or logical group
- [ ] Validate tests fail before implementing (TDD discipline)
- [ ] Run `go test ./...` after each phase
- [ ] Run `go test -race ./...` to verify thread-safety claims
