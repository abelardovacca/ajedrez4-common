# Public API Contract: Move Operations and Result Handling

**Version**: 1.0.0  
**Scope**: Move submission, draw claims, resignation, and result interpretation  
**Language**: Go  
**Stability**: Stable for v1; breaking changes require MAJOR version increment  
**Related**: [game.md](game.md) — Game aggregate root contract

---

## Move Submission Contract

### Input: UCI Coordinate Notation

Move commands use **lowercase UCI coordinate notation** with optional promotion suffix. Notation is **case-sensitive** and **deterministic** for all games.

#### Valid Move Formats

```go
// Standard move notation: source square + destination square
"e2e4"         // Pawn move: e2 → e4 (example: King's Pawn Opening)
"e1g1"         // King-side castling (identical notation to normal king move)
"e1c1"         // Queen-side castling (identical notation to normal king move)
"e5d6"         // En passant capture (identical notation to normal pawn capture)
"b1c3"         // Knight move
"a2a1q"        // Promotion: pawn a2 → a1, promote to Queen

// Alternative promotion syntax (both accepted)
"e7e8q"        // Standard format
"e7e8=Q"       // Equals-sign variant (also valid)
"e7e8=q"       // Lowercase promotion (also valid)
```

#### Invalid Move Formats

```go
// These strings are rejected with error status "invalid_notation":

"invalid"      // Not a valid square notation
"e2e4q"        // Promotion specified on non-promoting move
"e2E4"         // Capital letters not accepted (case-sensitive)
"E2E4"         // Uppercase squares rejected
"e2 e4"        // Spaces not allowed (no separators)
" e2e4"        // Leading/trailing whitespace not allowed
"e2e4 "        // Trailing whitespace not allowed
"e2e4+check"   // Extra annotations not allowed
"a1a2 draw"    // Draw claims not appended to move notation
""             // Empty string
```

#### Notation Validation

- **Syntax**: Exactly 4 characters (or 5-6 with promotion)
- **Square Format**: Two characters per square (file a-h, rank 1-8 lowercase only)
- **Promotion Suffix**: Optional `q|r|b|n|=q|=r|=b|=n` (no uppercase)
- **Case Sensitivity**: Lowercase letters only; uppercase rejects with `invalid_notation`

#### Semantic Validation

- Square syntax is validated in the adapter layer (returns `invalid_notation` for malformed input)
- Move legality is validated in the domain layer (returns `illegal_move` for legal-syntax but illegal-move)
- Promotion requirement is validated in the domain layer (returns `missing_promotion` if required but not provided)

### Output: MoveResult

```go
// MoveResult is the complete outcome of a move submission

type MoveResult struct {
    Status          MoveStatus         // Accepted, Illegal, GameFinished, InvalidNotation, OutOfTurn
    IsAccepted      bool               // Convenience: true iff Status == "accepted"
    NewGameState    *GameState         // Non-nil iff IsAccepted; new immutable state for continuation
    RejectionReason *MoveRejection     // Non-nil iff Status != "accepted"; explains rejection
    DrawDecision    *DrawDecision      // Non-nil iff draw-related decision needed (claim validation)
}

type MoveStatus string
const (
    Accepted            MoveStatus = "accepted"
    Illegal             MoveStatus = "illegal"
    GameAlreadyFinished MoveStatus = "game_finished"
    InvalidNotation     MoveStatus = "invalid_notation"
    OutOfTurn           MoveStatus = "out_of_turn"
)

// MoveRejection explains why a move was not accepted
type MoveRejection struct {
    Code    string  // Machine-readable error code (always non-empty)
    Message string  // Human-readable explanation
    Detail  string  // Optional additional context (may be empty)
}
```

#### MoveStatus Semantics

| Status | Meaning | NewGameState | RejectionReason | Can Retry? |
|--------|---------|--------------|-----------------|------------|
| `accepted` | Move was legal and applied | ✅ Non-nil (new state) | nil | N/A (next move) |
| `illegal` | Move violates chess rules | nil | ✅ Non-nil | Yes (after validation) |
| `out_of_turn` | Wrong color to move | nil | ✅ Non-nil | Yes (switch player) |
| `game_finished` | Game is already over | nil | ✅ Non-nil | No (game ended) |
| `invalid_notation` | Move string is malformed | nil | ✅ Non-nil | Yes (fix notation) |

#### Error Codes and Semantics

The `MoveRejection.Code` field provides machine-readable classification for error handling:

```go
// Move Legality Errors
"illegal_move"               // Generic: move violates chess rules
"path_blocked"               // Piece path is blocked by another piece
"moving_into_check"          // Move would leave/put own king in check
"no_piece_on_square"         // Source square is empty
"wrong_piece_color"          // Source square has opponent's piece
"moving_into_check"          // Move results in own king in check

// Promotion Errors
"missing_promotion"          // Pawn reaches promotion rank but no piece specified
"invalid_promotion_piece"    // Promotion to King or Pawn not allowed

// Draw Claim Errors (see contracts/draw.md)
"draw_claim_ineligible"      // Draw claim does not meet criteria

// State Errors
"out_of_turn"                // Wrong color to move
"game_finished"              // Game is not in progress

// Notation Errors
"invalid_notation"           // Move string is malformed
```

#### Determinism Guarantee

For any given Game state and valid move notation:
- Same input → Same output (MoveStatus, NewGameState)
- No randomness, no clock-dependent behavior
- Move notation produces identical results across runs and systems

---

## Draw Claim Contract

### ClaimDraw Input

```go
type DrawClaimType string
const (
    ThreefoldRepetition DrawClaimType = "threefold_repetition"
    FiftyMoveRule       DrawClaimType = "fifty_move_rule"
)

// ClaimDraw(claimType DrawClaimType) *MoveResult
// Submits a draw claim of the specified type
```

### Draw Claim Validation

**Threefold Repetition**:
- Eligible: Same board position (FEN-equivalent) has occurred 3 times in move history
- Includes initial position if moved to twice more (not just after that point)
- When eligible: Claim succeeds, game status becomes `draw_threefold`, outcome is Draw

**50-Move Rule**:
- Eligible: Last 50 moves contained no pawn moves and no captures
- Tracked via HalfMoveClock in FEN/BoardState
- When eligible: Claim succeeds, game status becomes `draw_fifty_move`, outcome is Draw

### Draw Claim Result

```go
type DrawDecision struct {
    ClaimType   DrawClaimType  // Type of claim submitted
    IsEligible  bool           // true if claim is valid; false if not (yet)
    Reason      string         // "eligible", "not_yet_threefold", "not_yet_fifty", etc.
}

// Returned in MoveResult.DrawDecision if applicable
// If IsEligible == true: game status changes to Draw
// If IsEligible == false: MoveStatus == "Illegal", RejectionReason.Code == "draw_claim_ineligible"
```

---

## Resignation Contract

### Resign Input

```go
type Color string
const (
    White Color = "white"
    Black Color = "black"
)

// Resign(resigningColor Color) *MoveResult
// Immediately ends the game with the opponent as winner
```

### Resignation Semantics

- **Immediate Effect**: Game status changes to terminal (Checkmate status with opponent as winner)
- **Outcome**: Winner = opponent color; Result = Win for opponent
- **Game State**: No change to board; only status and outcome change
- **Validation**: Can resign at any time, including when opponent is in check or checkmate
- **Result**: MoveStatus = "accepted"; NewGameState shows finished game

---

## Concurrency and Immutability

### Thread-Safe Move Operations

All move submission operations are thread-safe:

```go
game := NewGame("game1")
go func() {
    result := game.SubmitMove("e2e4")  // Safe: result independent
    // result.NewGameState is independent instance
}()
go func() {
    result := game.SubmitMove("e2e3")  // Safe: independent operation
    // Does not interfere with other goroutine
}()

// Original game is never modified by either operation
// Calling game.SubmitMove many times concurrently is safe
```

### No Shared Mutable State

- Each `MoveResult.NewGameState` is an independent immutable snapshot
- Original Game passed to SubmitMove is never modified
- Safe for distributed systems and concurrent clients

---

## Error Handling Best Practices

### Check MoveStatus Before Using Result

```go
result := game.SubmitMove("e2e4")

if result.Status == "accepted" {
    nextGame := result.NewGameState  // Safe: accepted moves produce new state
    // Continue playing with nextGame
} else {
    err := result.RejectionReason
    log.Printf("Move rejected: %s (%s): %s", err.Code, err.Message, err.Detail)
    // Current game state unchanged; retry or ask for different move
}
```

### Use Error Codes for Machine Handling

```go
if result.Status != "accepted" {
    switch result.RejectionReason.Code {
    case "illegal_move":
        // Standard chess rule violation
        showUI("That move is illegal")
    case "out_of_turn":
        // Wrong color to move
        showUI("It's the other player's turn")
    case "invalid_notation":
        // Malformed move string
        showUI("That doesn't look like a valid move (try e2e4)")
    default:
        showUI(result.RejectionReason.Message)
    }
}
```

---

## Round-Trip Determinism

Move operations preserve determinism for serialization and replay:

```go
game1 := NewGame("match1")
game1 = game1.SubmitMove("e2e4").NewGameState
game1 = game1.SubmitMove("c7c5").NewGameState

// Export position
fen := game1.ExportFEN()

// Restore to equivalent state
game2, _ := NewGameFromFEN("match2", fen)

// Same move sequence produces same result
result1 := game1.SubmitMove("d2d4")
result2 := game2.SubmitMove("d2d4")

result1.Status == result2.Status                           // true
result1.NewGameState.ExportFEN() == result2.NewGameState.ExportFEN()  // true
```

---

## API Stability and Versioning

**v1.0.0 Guarantees**:
- Move notation formats are stable; new formats only in v2+
- Error codes are stable; new codes only in v2+
- MoveStatus enum is stable; new statuses only in v2+
- MoveRejection structure is stable; new fields only in v2+

**v2.0.0+ Breaking Changes**:
- New move notation formats (e.g., algebraic notation)
- New MoveStatus values
- New error codes
- Structural changes to MoveResult or MoveRejection

Consumers relying on v1.0.0 contracts are guaranteed compatibility within v1.x releases.
