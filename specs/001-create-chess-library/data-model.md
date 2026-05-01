# Data Model: Programmatic Chess Library

**Date**: 2026-05-01  
**Feature**: Programmatic Chess Library  
**Architecture Layer**: Domain (core entities and aggregates)

## Aggregate Root: Game

**Purpose**: Central entity representing a complete chess match lifecycle.  
**Scope**: One match from start to finish (or paused state).  
**Immutability**: Each operation returns a new Game instance; original is not modified.

### Game Fields

```go
type Game struct {
    ID              string           // Unique identifier for this match
    Status          GameStatus       // Current state (InProgress, Checkmate, Stalemate, DrawClaimed, etc.)
    Board           BoardState       // Current board configuration and piece positions
    ActivePlayer    Color            // Side to move (White or Black)
    MoveHistory     []Move           // Chronological sequence of accepted moves (for repetition/50-move tracking)
    LastMove        *Move            // Most recent accepted move (for checking en passant eligibility)
    GameOutcome     *Outcome         // Non-nil only when Status is terminal (Checkmate, Stalemate, Draw)
}
```

### Game Status Enum

```
InProgress        // Game is active and awaiting next move
Checkmate         // Checkmate reached; game finished with winner
Stalemate         // Stalemate reached; game finished as draw
DrawClaimedValid  // Draw claim was validated; game finished
DrawDeclined      // Draw claim was made but caller did not accept
InsufficientMaterial // Detected automatically; game finished as draw
```

### Game Outcome Struct

```go
type Outcome struct {
    Result      Result   // Win/Loss/Draw indicator
    Winner      Color    // Non-nil if Result is Win
    DrawReason  string   // "threefold", "fifty_move", "insufficient_material", or other
}

type Result int
const (
    White_Wins Result = iota
    Black_Wins
    Draw
)
```

## Value Object: BoardState

**Purpose**: Immutable snapshot of all pieces, rights, and counters.  
**Scope**: Complete state needed for FEN round-trip and rule validation.  
**Key Invariant**: Exactly one white king and one black king must exist on the board.

### BoardState Fields

```go
type BoardState struct {
    Squares          [8][8]Piece         // Board grid: Square[rank][file]
    WhiteCastleKing  bool                // King-side castling right available for white
    WhiteCastleQueen bool                // Queen-side castling right available for white
    BlackCastleKing  bool                // King-side castling right available for black
    BlackCastleQueen bool                // Queen-side castling right available for black
    EnPassantTarget  *Square             // En passant target square (non-nil only if en passant is legal)
    HalfMoveClock    int                 // 50-move rule counter (increments on non-pawn moves and non-captures)
    FullMoveNumber   int                 // Move count (increments after black's move)
}

type Piece struct {
    Color   Color  // White or Black
    Type    PieceType
    // Empty square is represented as Color=None, Type=None
}

type PieceType int
const (
    King PieceType = iota
    Queen
    Rook
    Bishop
    Knight
    Pawn
    None // Empty square
)

type Color int
const (
    White Color = iota
    Black
    None // No piece
)

type Square struct {
    File int // 0-7 representing a-h
    Rank int // 0-7 representing 1-8
}
```

## Value Object: Move (Input Command)

**Purpose**: Caller's request to execute a move.  
**Scope**: Single move in UCI notation with optional promotion piece.  
**Validation**: Performed by the game service; not validated in the move object itself.

### Move Fields

```go
type Move struct {
    FromSquare     Square      // Starting square (e.g., e2)
    ToSquare       Square      // Destination square (e.g., e4)
    PromotionPiece *PieceType  // Non-nil only for pawn promotion (Queen, Rook, Bishop, Knight)
    DrawClaim      DrawClaim   // Non-nil if this move includes a draw claim (optional)
}

type DrawClaim struct {
    Type  ClaimType
}

type ClaimType int
const (
    ThreefoldRepetition ClaimType = iota
    FiftyMoveRule
    Resignation         // Player resigns (not a draw)
)

// UCI notation parser produces Move from "e2e4", "e7e8q", "a8b8 draw_claim_threefold"
// The parser validates notation syntax; semantic validation (legality) is done by game service
```

## Value Object: MoveResult (Operation Output)

**Purpose**: Outcome of a move submission attempt.  
**Scope**: Accepted, rejected, or draw-related response.  
**Immutability**: Caller receives this result but does not mutate game state directly.

### MoveResult Fields

```go
type MoveResult struct {
    Status          MoveStatus      // Accepted, Illegal, DrawClaimed, etc.
    NewGameState    *Game           // Non-nil if Status is Accepted (the new immutable state)
    RejectionReason *RejectionReason // Non-nil if Status is Illegal or other failure
    DrawEligibility *DrawInfo       // Non-nil if draw-related decision needed
}

type MoveStatus int
const (
    Accepted MoveStatus = iota
    Illegal
    GameAlreadyFinished
    InvalidNotation
)

type RejectionReason struct {
    Code    string  // "illegal_move", "out_of_turn", "path_blocked", "check", etc.
    Message string  // Human-readable explanation
}

type DrawInfo struct {
    IsEligible          bool       // Can the draw claim succeed now?
    ReasonIfIneligible  string     // "not_yet_threefold", "not_yet_fifty", or nil if eligible
}
```

## Value Object: GameStateSnapshot

**Purpose**: Explicit immutable snapshot suitable for transmission or persistence.  
**Scope**: Serializable view of the current game.  
**Equivalence**: Two snapshots with identical FEN and move history are strategically equivalent.

### GameStateSnapshot Fields

```go
type GameStateSnapshot struct {
    GameID              string          // Reference to game instance
    Status              GameStatus      // Current status
    FEN                 string          // Canonical FEN representation
    MoveHistoryUCI      []string        // Chronological sequence of moves in UCI notation
    ActivePlayer        Color           // Side to move
    MoveCount           int             // Total full moves played
    DrawClaimPending    *DrawClaim      // Non-nil if a draw claim awaits acceptance
}

// Snapshots are immutable and safe for concurrent access
// They can be serialized to JSON/protobuf for transmission to client/server
// They can be deserialized and restored to create a new Game instance
```

## Value Object: GameInitializer (Internal Factory Pattern)

**Purpose**: Internal helper encapsulating game creation with standard or custom initial position.  
**Scope**: Configurable starting position (currently standard chess only).  
**Public API**: GameInitializer is NOT exposed; callers use `NewGame()` and `NewGameFromFEN()` factories (see contracts/game.md).  
**Architecture Layer**: Internal domain service; implementation detail hidden behind public factory functions.

### GameInitializer Fields

```go
// Internal type; NOT exported in public API
type GameInitializer struct {
    ID            string      // Optional; generated if empty
    InitialFEN    string      // Default to standard starting position
    Rules         RuleSet     // Default to standard chess rules
}

type RuleSet int
const (
    Standard RuleSet = iota
    // Other variants deferred to future versions
)

// Internal factory pattern:
// game := NewGame(GameInitializer{})  // NOT exposed in public API
// 
// Public API (contracts/game.md):
// game := NewGame(gameID string)  // Creates standard-position game
// game := NewGameFromFEN(gameID string, fenString string)  // Restores from FEN
```

**Tasks Covering Factory Pattern**:
- T034: Implement NewGame factory → uses GameInitializer internally
- T070: Implement NewGameFromFEN factory → uses FEN parsing internally

## Entity: Move Validator (Aggregate Service)

**Purpose**: Pure function to check move legality without state modification.  
**Scope**: Validates move against current board state and rules.  
**Testability**: Can be unit tested with isolated BoardState inputs.

### Move Validator Responsibilities

```
ValidateMove(boardState BoardState, move Move) → ValidationResult

ValidationResult:
  - IsLegal bool
  - Issues []RuleViolation  // List of all violated rules

RuleViolation:
  - Rule        string  // "kings_in_check", "path_blocked", "no_castling_right", etc.
  - Description string  // Human-readable
```

## Entity: Rule Engine (Aggregate Service)

**Purpose**: Pure functions to detect end-of-game conditions.  
**Scope**: Checkmate, stalemate, insufficient material, threefold, 50-move.  
**Testability**: Can be unit tested with isolated board states and move histories.

### Rule Engine Responsibilities

```
IsCheckmate(boardState, activePlayer) → bool
IsStalemate(boardState, activePlayer) → bool
IsInsufficientMaterial(boardState) → bool
IsThreefoldRepetitionEligible(moveHistory, currentBoardState) → bool
IsFiftyMoveRuleEligible(boardState.HalfMoveClock) → bool
```

## Value Object: FEN Handler

**Purpose**: Encode/decode FEN format for state serialization.  
**Scope**: Deterministic round-trip conversion between Game and FEN string.  
**Validation**: Rejects malformed or impossible board states.

### FEN Handler Responsibilities

```
EncodeToFEN(gameState Game) → (fenString string, error)
DecodeFENToBoard(fenString string) → (boardState BoardState, error)

// Example round-trip:
// fenStr := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
// board, _ := DecodeFEN(fenStr)
// newFenStr, _ := EncodeFEN(board) == fenStr
```

## Value Object: UCI Notation Handler

**Purpose**: Parse UCI move notation into Move objects.  
**Scope**: Deterministic parsing of move strings like "e2e4", "e7e8q".  
**Validation**: Rejects syntactically invalid notation; semantic validation deferred to move validator.

### UCI Notation Handler Responsibilities

```
ParseMove(notation string) → (Move, error)
EncodeMoveToUCI(move Move) → (notation string, error)

// Example:
// move, _ := ParseMove("e2e4")        // Normal move
// move, _ := ParseMove("e7e8q")       // Pawn promotion
// move, _ := ParseMove("e8g8")        // Castle king-side (notation is same as normal move)
```

## Diagram: Entity Relationships

```
┌─────────────────────────────────────────────────────────────┐
│                      Game (Aggregate Root)                  │
│  - ID                                                        │
│  - Status                                                    │
│  - Board (BoardState)  ←──────┐                             │
│  - ActivePlayer               │                             │
│  - MoveHistory []Move         │                             │
│  - LastMove                   │                             │
│  - GameOutcome (optional)     │                             │
└─────────────────────────────────────────────────────────────┘
                                 │
                    ┌────────────┴──────────────┐
                    │                           │
        ┌──────────────────────────┐   ┌──────────────────────┐
        │     BoardState           │   │   Move (Input)       │
        │  (Value Object)          │   │  (Value Object)      │
        │  - Squares [8][8]Piece   │   │  - FromSquare        │
        │  - Castling rights (4)   │   │  - ToSquare          │
        │  - En passant target     │   │  - Promotion piece   │
        │  - Half/full move count  │   │  - Draw claim        │
        └──────────────────────────┘   └──────────────────────┘
                    │
                    │ (Validated by)
                    │
        ┌──────────────────────────────────────────────────┐
        │        Move Validator (Service)                  │
        │  ValidateMove(BoardState, Move)                  │
        │    → ValidationResult (isLegal, violations)      │
        └──────────────────────────────────────────────────┘

┌──────────────────────────┐
│   MoveResult             │
│   (Value Object)         │
│  - Status (Accepted/Illegal)
│  - NewGameState *Game    │
│  - RejectionReason       │
│  - DrawEligibility       │
└──────────────────────────┘
         ↑
         │ (Returned by)
         │
┌──────────────────────────────────────────────────┐
│   GameService (Application Layer)                │
│  SubmitMove(game, move) → MoveResult             │
│  ClaimDraw(game, claim) → MoveResult             │
│  ExportToFEN(game) → FEN string                  │
│  RestoreFromFEN(fenString) → Game               │
└──────────────────────────────────────────────────┘

┌──────────────────────────┐
│   Rule Engine (Service)  │
│  - Checkmate detection   │
│  - Stalemate detection   │
│  - Draw eligibility      │
└──────────────────────────┘

┌──────────────────────────────────────────────────┐
│   FEN Handler (Adapter)                          │
│  EncodeToFEN(Game) → FEN string                  │
│  DecodeFENToBoard(string) → BoardState           │
└──────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────┐
│   UCI Handler (Adapter)                          │
│  ParseMove(notation) → Move                      │
│  EncodeMoveToUCI(Move) → notation string         │
└──────────────────────────────────────────────────┘
```

## Architectural Principles Applied

**Domain Integrity**: All entities are defined with chess semantics only; no transport, UI, or storage concerns. Rules are pure functions suitable for testing in isolation.

**Clean Architecture**: Entities (Game, BoardState, Move) live in domain layer. Services (GameService, MoveValidator, RuleEngine) are application layer. Adapters (FEN/UCI handlers) translate between domain and external representations.

**Immutability**: Game, BoardState, Move, MoveResult, and GameStateSnapshot are immutable value objects. Each operation returns a new instance; originals are never modified.

**Thread-Safety**: Immutable snapshots can be safely shared across goroutines. No synchronization primitives (locks, channels) required for concurrent operations on different game instances.

**Testability**: Each entity and service can be unit tested with concrete inputs/outputs. No mocking framework needed for domain tests.
