# Public API Contract: Game Aggregate and Operations

**Version**: 1.0.0  
**Scope**: Programmatic Chess Library public interface  
**Language**: Go  
**Stability**: Stable for v1; breaking changes require MAJOR version increment

## Entity Terminology

**Important**: This contract uses precise terminology to distinguish domain objects from returned values:

- **Game** (aggregate root): Internal mutable-at-creation entity representing one match lifecycle. This is what `NewGame` returns.
- **GameState** (returned from operations): Immutable snapshot of Game suitable for continuation and external transmission. Returned by `SubmitMove`, `ClaimDraw`, `Resign`.
- **BoardState** (value object): Complete board configuration including pieces, castling rights, en passant, and move counters.
- **Move** (domain object): Domain representation of a move (from square, to square, optional promotion).
- **Move notation** (string): UCI coordinate representation ("e2e4", "e7e8q", etc.) for input/output serialization.

Throughout this contract, methods return **GameState**, not Game. This enforces immutability semantics: the original Game is never modified.

## Package Export: game

The primary entry point is the `game` package (or root package of ajedrez4-common).

### Factory Function

```go
// NewGame creates a new chess game in the standard starting position.
// Returns a new Game instance ready for move submission.
// Errors: None (standard position is always valid)
func NewGame(gameID string) *Game {
    // Implementation: initialize empty board, place standard pieces, set status=InProgress
}

// NewGameFromFEN restores a game from a FEN string.
// Returns a new Game instance with the imported position.
// Errors: InvalidFEN if the string is malformed or represents an illegal position
func NewGameFromFEN(gameID string, fenString string) (*Game, error) {
    // Implementation: parse FEN, validate board legality, create Game with imported board state
}
```

### Game Public Interface

```go
type Game interface {
    // Accessors (read-only, no mutation)
    ID() string                              // Return game identifier
    Status() GameStatus                      // Current game status (InProgress, Checkmate, etc.)
    ActivePlayer() Color                     // Color to move (White or Black)
    Board() *BoardState                      // Current board state
    LastMove() string                        // Most recent accepted move in UCI notation (nil if none)
    MoveHistory() []string                   // All accepted moves in chronological order in UCI notation
    Outcome() *GameOutcome                   // Non-nil only when game is finished
    ExportFEN() string                       // Current position as FEN string
    
    // Mutations (return new Game, do not modify receiver)
    SubmitMove(moveNotation string) (*MoveResult, error) // Submit move in UCI notation
    ClaimDraw(claimType DrawClaimType) *MoveResult      // Claim draw by threefold or 50-move rule
    Resign(resigningColor Color) *MoveResult            // Player resigns (game ends immediately)
    
    // Type methods for identity and equality
    Equals(other *Game) bool                 // Deep equality check (state, history, outcome)
}

type GameStatus string
const (
    InProgress           GameStatus = "in_progress"
    WhiteCheckmate       GameStatus = "white_checkmate"
    BlackCheckmate       GameStatus = "black_checkmate"
    Stalemate            GameStatus = "stalemate"
    DrawThreefold        GameStatus = "draw_threefold"
    DrawFiftyMove        GameStatus = "draw_fifty_move"
    DrawInsufficientMat  GameStatus = "draw_insufficient_material"
    DrawResignation      GameStatus = "draw_resignation"
)

type Color string
const (
    White Color = "white"
    Black Color = "black"
)
```

## Contract: Move Input/Output

### Move Submission

**Input**: UCI Coordinate Notation

```go
// Valid formats:
"e2e4"         // Normal move from e2 to e4
"e7e8q"        // Pawn promotion to queen
"e7e8=Q"       // Alternative promotion syntax (also accepted)
"e1g1"         // King-side castling (notation identical to normal move)
"e1c1"         // Queen-side castling
"e5d6"         // En passant capture (notation same as normal move)

// Invalid formats (rejected with error):
"e2e4q"        // Promotion on non-promoting move (error)
"invalid"      // Malformed string (error)
"E2E4"         // Capital letters not accepted (case-sensitive; lowercase only)
```

**Output**: MoveResult

```go
type MoveResult struct {
    Status              MoveStatus         // Accepted, Illegal, GameFinished, InvalidNotation
    IsAccepted          bool               // Shorthand: true iff Status == Accepted
    NewGameState        *Game              // Non-nil iff IsAccepted; new immutable game state
    RejectionReason     *MoveRejection     // Non-nil iff Status != Accepted
    DrawDecision        *DrawDecision      // Non-nil iff draw claim is pending (awaiting acceptance)
}

type MoveStatus string
const (
    Accepted            MoveStatus = "accepted"
    Illegal             MoveStatus = "illegal"
    GameAlreadyFinished MoveStatus = "game_finished"
    InvalidNotation     MoveStatus = "invalid_notation"
    OutOfTurn           MoveStatus = "out_of_turn"
)

type MoveRejection struct {
    Code    string  // Machine-readable error code
    Message string  // Human-readable explanation
    Detail  string  // Optional: additional technical detail
}

// Example codes:
// "illegal_move"           - Piece cannot move to destination (path blocked, attacked king, etc.)
// "out_of_turn"            - Wrong color to move
// "game_finished"          - Game is not in progress
// "invalid_notation"       - Move string is malformed
// "no_piece_on_square"     - Source square is empty
// "wrong_piece_color"      - Source square has opponent's piece
// "missing_promotion"      - Pawn reaches last rank but no promotion specified
// "invalid_promotion_piece"- Promotion to king or pawn not allowed
// "draw_claim_ineligible"  - Draw claim does not meet criteria (not threefold/50-move yet)
```

### Draw Claim Input/Output

```go
type DrawClaimType string
const (
    ThreefoldRepetition DrawClaimType = "threefold_repetition"
    FiftyMoveRule       DrawClaimType = "fifty_move_rule"
)

// ClaimDraw submits a draw claim
// The library validates the claim and returns MoveResult with DrawDecision non-nil
// If valid, the game status changes to draw; if invalid, move is rejected

type DrawDecision struct {
    ClaimType   DrawClaimType
    IsEligible  bool            // true if claim is valid; false if not (yet)
    Reason      string          // "eligible", "not_yet_threefold", "not_yet_fifty", etc.
}
```

## Contract: State Export/Import

### FEN Export

```go
// ExportFEN returns the current position as a valid FEN string.
// Deterministic: Same board state always produces identical FEN.
// Format: "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1" (standard starting position)
//
// Round-trip guarantees:
//   game1 := NewGame("game1")
//   fen := game1.ExportFEN()
//   game2 := NewGameFromFEN("game2", fen)
//   game2.ExportFEN() == fen  // Always true
//
func (g *Game) ExportFEN() string
```

### FEN Import

```go
// NewGameFromFEN restores a game from a FEN string.
// Returns (*Game, error) where:
//   - Game is non-nil and valid iff error is nil
//   - error is non-nil iff FEN is malformed or illegal
//
// Validation checks:
//   - Exactly one white king and one black king
//   - Kings not in check in impossible ways (e.g., both in check, pawn on rank 1/8)
//   - Castling rights consistent with king/rook positions (NOT checked; assumed caller provides valid FEN)
//   - En passant target square is only set if a pawn can legally capture there (validated)
//
// Errors returned as error interface with underlying type *FENError:
//   type FENError struct {
//       Code    string  // "invalid_format", "illegal_position", "missing_white_king", etc.
//       Message string  // Human-readable description
//   }
//
func NewGameFromFEN(gameID string, fenString string) (*Game, error)
```

## Contract: Concurrency Semantics

**Thread-Safety Model**: Immutable Snapshots

```go
// Game instances are immutable after creation.
// Every operation that would change state returns a NEW Game instance.
// The original Game is never modified.
//
// This allows safe concurrent access:
//   game1 := NewGame("game1")
//   
//   go func() {
//       result1 := game1.SubmitMove("e2e4")  // Returns new game state
//       game2 := result1.NewGameState        // Use new state
//   }()
//   
//   go func() {
//       result2 := game1.SubmitMove("d2d4")  // Also starts from game1 (no race)
//       game3 := result2.NewGameState
//   }()
//   
//   // game1 is never modified; no synchronization needed
//
// DO NOT: Modify Game fields directly (all fields are read-only)
// DO: Use SubmitMove, ClaimDraw, etc. to get new state
// DO: Share Game instances across goroutines freely (no mutations)
```

## Contract: Error Handling

**Error Reporting Model**: Explicit Error Types

All errors are returned as the `error` interface with concrete underlying types:

```go
// MoveError indicates a move submission failed
type MoveError struct {
    Code    string  // Machine-readable code
    Message string  // Human-readable message
}

// FENError indicates FEN parsing or validation failed
type FENError struct {
    Code    string  // "invalid_format", "illegal_position", etc.
    Message string
}

// NotationError indicates UCI notation parsing failed
type NotationError struct {
    Code    string  // "invalid_format", "out_of_bounds", etc.
    Message string
}

// Usage pattern:
//   result, err := NewGameFromFEN("game1", fenStr)
//   if err != nil {
//       fenErr, ok := err.(*FENError)
//       if ok {
//           fmt.Printf("FEN Error (%s): %s\n", fenErr.Code, fenErr.Message)
//       }
//   }
```

## Contract: Determinism and Stability

**Deterministic Behavior**: Identical inputs always produce identical outputs

```go
// Same starting position + same move sequence always produces same game state
game1 := NewGame("game1")
for _, move := range []string{"e2e4", "c7c5", "g1f3"} {
    result, _ := game1.SubmitMove(move)
    game1 = result.NewGameState
}

game2 := NewGame("game2")
for _, move := range []string{"e2e4", "c7c5", "g1f3"} {
    result, _ := game2.SubmitMove(move)
    game2 = result.NewGameState
}

game1.ExportFEN() == game2.ExportFEN()  // Always true
```

**Move Notation Stability**: UCI notation is canonical and deterministic

```go
// Every move has a unique and stable UCI representation
// Promotion moves always include the piece: "e7e8q" (not "e7e8" with separate promotion)
// Castling uses normal notation: "e1g1" for king-side, "e1c1" for queen-side
// En passant uses normal notation: "e5d6" (same as regular capture)
```

**Version Compatibility**: v1.0.0 is stable

- Move notation format will not change
- FEN format will not change
- Error code set will not shrink (only expand)
- Game interface will not remove methods (only add)
- Breaking changes increment to v2.0.0
