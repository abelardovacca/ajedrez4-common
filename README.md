# ajedrez4-common: Programmatic Chess Library

A pure Go library for programmatic chess game management. Supports full standard chess rules, immutable state transitions, FEN export/import, and UCI coordinate notation.

## Overview

This library provides a clean, immutable API for playing and managing chess games programmatically. It is designed to be consumed by server and client repositories without requiring those systems to implement any chess rules.

**Module**: `github.com/ajedrez4/ajedrez4-common`  
**Language**: Go 1.22+  
**Dependencies**: None (pure domain library)  
**Thread Safety**: Fully thread-safe via immutable snapshots

## Features

- Create games in standard starting position or restore from FEN
- Submit moves using UCI coordinate notation (`e2e4`, `e7e8q`, `e1g1`)
- Full rule enforcement: all piece types, castling, en passant, promotion
- Check, checkmate, and stalemate detection
- Draw conditions: threefold repetition (claim-based), 50-move rule (claim-based), insufficient material (automatic)
- Export/import game state using standard FEN notation
- Immutable state transitions: each operation returns a new game instance
- Thread-safe: multiple goroutines can safely use different game snapshots concurrently

## Installation

```bash
go get github.com/ajedrez4/ajedrez4-common
```

## Quick Start

```go
package main

import (
    "fmt"
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Create a new game
    game := chess.NewGame("match-1")

    // Submit moves in UCI notation
    result := game.SubmitMove("e2e4")
    if result.IsAccepted {
        game = result.NewGameState
        fmt.Println("Move accepted, FEN:", game.ExportFEN())
    }

    // Submit another move
    result = game.SubmitMove("e7e5")
    if result.IsAccepted {
        game = result.NewGameState
    }

    // Check game status
    fmt.Println("Status:", game.Status())
    fmt.Println("Active player:", game.ActivePlayer())
}
```

## API Reference

### Factory Functions

```go
// Create a new game in standard starting position
game := chess.NewGame(gameID string) *chess.Game

// Restore a game from a FEN string
game, err := chess.NewGameFromFEN(gameID string, fenString string) (*chess.Game, error)
```

### Game Accessors

```go
game.ID() string                // Game identifier
game.Status() chess.GameStatus  // InProgress, Checkmate, Stalemate, etc.
game.ActivePlayer() chess.Color // White or Black
game.Board() chess.BoardState   // Current board state
game.LastMove() string          // Most recent move in UCI notation (empty if none)
game.MoveHistory() []string     // All accepted moves in UCI notation
game.Outcome() *chess.GameOutcome // Non-nil only when game is finished
game.ExportFEN() string         // Current position as FEN string
```

### Game Mutations (return new game state)

```go
// Submit a move in UCI notation
result := game.SubmitMove(notation string) *chess.MoveResult

// Claim a draw by threefold repetition or 50-move rule
result := game.ClaimDraw(claimType chess.DrawClaimType) *chess.MoveResult

// Resign (ends game immediately)
result := game.Resign(resigningColor chess.Color) *chess.MoveResult
```

### MoveResult

```go
type MoveResult struct {
    Status          MoveStatus     // "accepted", "illegal", "game_finished", "invalid_notation", "out_of_turn"
    IsAccepted      bool           // true iff Status == "accepted"
    NewGameState    *Game          // Non-nil iff IsAccepted
    RejectionReason *MoveRejection // Non-nil iff not accepted
    DrawDecision    *DrawDecision  // Non-nil iff draw claim was processed
}
```

### Move Notation

UCI coordinate notation:
- Normal move: `e2e4`
- Promotion: `e7e8q` (q=queen, r=rook, b=bishop, n=knight)
- Castling: `e1g1` (king-side), `e1c1` (queen-side) — same as normal king move
- En passant: `e5d6` — same as normal pawn capture notation

### Error Codes

| Code | Meaning |
|------|---------|
| `illegal_move` | Piece cannot move to destination |
| `out_of_turn` | Wrong color to move |
| `game_finished` | Game is already over |
| `invalid_notation` | Move string is malformed |
| `path_blocked` | Piece path is blocked |
| `moving_into_check` | Move would leave king in check |
| `no_piece_on_square` | Source square is empty |
| `wrong_piece_color` | Source square has opponent's piece |
| `missing_promotion` | Pawn reaches last rank but no promotion specified |
| `invalid_promotion_piece` | Promotion to king or pawn not allowed |
| `draw_claim_ineligible` | Draw claim does not meet eligibility criteria |

## FEN Support

```go
// Export current position
fen := game.ExportFEN()
// Example: "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"

// Restore from FEN
game, err := chess.NewGameFromFEN("restored-match", fen)
if err != nil {
    // Handle InvalidFEN error
}

// FEN round-trip is always deterministic
fen2 := game.ExportFEN()
// fen2 == fen (guaranteed)
```

## Concurrency

```go
// Safe: operate on different snapshots concurrently
go func() {
    result := game.SubmitMove("e2e4")
    _ = result.NewGameState
}()
go func() {
    result := game.SubmitMove("d2d4")
    _ = result.NewGameState
}()
// Original game is never modified by either goroutine
```

## Architecture

This library follows Clean Architecture principles:
- **Domain layer** (`internal/domain/`): Chess rules, move validation, board state — framework-independent
- **Adapters layer** (`internal/adapters/`): FEN encoding/decoding, error types for external consumers
- **Public API** (root package): Thin wrapper providing the stable v1.0.0 interface

## License

See LICENSE file.
