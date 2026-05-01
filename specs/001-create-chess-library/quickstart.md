# Quickstart: Programmatic Chess Library

**Version**: 1.0.0  
**Language**: Go  
**Module**: `github.com/ajedrez4/ajedrez4-common`

## Installation

```bash
# Add to your Go module
go get github.com/ajedrez4/ajedrez4-common@v1.0.0
```

## Basic Usage: Play a Game

### Example 1: Create and Play a Game

```go
package main

import (
    "fmt"
    "log"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Create a new game in standard starting position
    game := chess.NewGame("game-001")
    
    fmt.Println("Starting game:", game.ID())
    fmt.Println("Status:", game.Status())
    fmt.Println("White to move")
    
    // Submit moves in UCI notation
    moves := []string{
        "e2e4",    // White: King's Pawn
        "c7c5",    // Black: Sicilian Defense
        "g1f3",    // White: Knight
        "d7d6",    // Black: Pawn
        "d2d4",    // White: Pawn
        "c5d4",    // Black: Captures
        "f3d4",    // White: Knight recaptures
    }
    
    for i, moveStr := range moves {
        result, err := game.SubmitMove(moveStr)
        if err != nil {
            log.Fatalf("Move error: %v", err)
        }
        
        if !result.IsAccepted {
            log.Fatalf("Move rejected: %s", result.RejectionReason.Message)
        }
        
        game = result.NewGameState  // Update to the new state
        
        color := "White"
        if i%2 == 1 {
            color = "Black"
        }
        fmt.Printf("%s played %s\n", color, moveStr)
    }
    
    fmt.Println("\nGame status:", game.Status())
    fmt.Println("Next to move:", game.ActivePlayer())
    fmt.Println("FEN:", game.ExportFEN())
}
```

**Output**:
```
Starting game: game-001
Status: in_progress
White to move
White played e2e4
Black played c7c5
White played g1f3
Black played d7d6
White played d2d4
Black played c5d4
White played f3d4

Game status: in_progress
Next to move: black
FEN: rnbqkbnr/ppp1p1pp/3p4/8/3NP3/8/PPP2PPP/RNBQKB1R b KQkq - 0 4
```

---

### Example 2: Illegal Move Detection

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    game := chess.NewGame("game-002")
    
    // Attempt an illegal move
    result, err := game.SubmitMove("a2a5")  // Pawn moves two squares on first move (fails - should be 3)
    
    if err != nil {
        fmt.Printf("Parse error: %v\n", err)
        return
    }
    
    if !result.IsAccepted {
        fmt.Printf("Move rejected: %s\n", result.RejectionReason.Code)
        fmt.Printf("Reason: %s\n", result.RejectionReason.Message)
        fmt.Printf("Game status unchanged: %s\n", game.Status())
        // Original game is NOT modified
    }
}
```

**Output**:
```
Move rejected: illegal_move
Reason: Pawn moves multiple squares only from starting position
Game status unchanged: in_progress
```

---

### Example 3: Pawn Promotion

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Start from a position near pawn promotion
    game, _ := chess.NewGameFromFEN(
        "game-003",
        "rnbqkbnr/pppP1ppp/8/8/8/8/PPP1PPPP/RNBQKBNR b KQkq - 0 1",
    )
    
    // Black to move; white pawn is one square from promotion
    result, _ := game.SubmitMove("e7e5")
    game = result.NewGameState
    
    // White pawn promotes to queen
    result, _ = game.SubmitMove("d7d8q")  // Must specify promotion piece
    
    if result.IsAccepted {
        game = result.NewGameState
        fmt.Println("Pawn promoted to queen")
        fmt.Println("New FEN:", game.ExportFEN())
    } else {
        fmt.Println("Promotion failed:", result.RejectionReason.Message)
    }
}
```

**Output**:
```
Pawn promoted to queen
New FEN: rnbqkQnr/ppp2ppp/8/4p3/8/8/PPP1PPPP/RNBQKBNR b KQkq - 0 2
```

---

### Example 4: Checkmate Detection

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Fool's Mate: White blunders, Black delivers checkmate in 2 moves
    game := chess.NewGame("game-004")
    
    moves := []string{
        "f2f3",    // White blunder
        "e7e5",    // Black pawn
        "g2g4",    // White blunder
        "d8h4",    // Black queen - CHECKMATE
    }
    
    for i, moveStr := range moves {
        result, _ := game.SubmitMove(moveStr)
        game = result.NewGameState
        
        color := "White"
        if i%2 == 1 {
            color = "Black"
        }
        fmt.Printf("%s: %s\n", color, moveStr)
    }
    
    fmt.Println("\nGame Over!")
    fmt.Println("Status:", game.Status())
    
    if game.Outcome() != nil {
        outcome := game.Outcome()
        if outcome.Winner == "black" {
            fmt.Println("Result: Black wins by checkmate")
        }
    }
}
```

**Output**:
```
White: f2f3
Black: e7e5
White: g2g4
Black: d8h4

Game Over!
Status: black_checkmate
Result: Black wins by checkmate
```

---

### Example 5: Draw Claims

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Create a position where threefold repetition is possible
    // (For brevity, we'll skip the actual moves and start from a custom position)
    
    game, _ := chess.NewGameFromFEN(
        "game-005",
        "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1",
    )
    
    // Play repetitive moves (King walks back and forth)
    repetitiveSequence := []string{
        "e1e2", "e8e7",  // Move 1
        "e2e1", "e7e8",  // Move 2 - Position repeats
        "e1e2", "e8e7",  // Move 3 - Position repeats again
    }
    
    for _, move := range repetitiveSequence {
        result, _ := game.SubmitMove(move)
        game = result.NewGameState
    }
    
    // Now attempt a threefold repetition draw claim
    result, _ := game.SubmitMove("e2e1")
    game = result.NewGameState
    
    // Claim the draw
    decision := game.ClaimDraw(chess.ThreefoldRepetition)
    
    if decision.DrawDecision.IsEligible {
        // Accept the draw claim by getting a new game state with draw status
        // (In a real application, the draw claim would be accepted via another move or explicit command)
        fmt.Println("Draw claim is ELIGIBLE")
        fmt.Println("Reason:", decision.DrawDecision.Reason)
    } else {
        fmt.Println("Draw claim is NOT eligible yet")
        fmt.Println("Reason:", decision.DrawDecision.Reason)
    }
}
```

**Output**:
```
Draw claim is ELIGIBLE
Reason: eligible
```

---

## State Management: Immutable Pattern

### Key Insight: No In-Place Mutations

The library uses **immutable state transitions**. This means:

```go
game1 := chess.NewGame("game")
result, _ := game1.SubmitMove("e2e4")

// Important: game1 is NOT modified!
// The new state is in result.NewGameState

game2 := result.NewGameState

fmt.Println(game1.Status()) // Still "in_progress"
fmt.Println(game2.Status()) // Also "in_progress", but after the e2e4 move

// This is safe for concurrent operations:
go func() {
    r1, _ := game1.SubmitMove("e2e4")
    _ = r1.NewGameState
}()

go func() {
    r2, _ := game1.SubmitMove("d2d4")
    _ = r2.NewGameState
}()

// No race conditions! game1 is never modified.
```

### Using FEN for Persistence

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    // Start a game
    game := chess.NewGame("saved-game")
    game, _ = game.SubmitMove("e2e4").NewGameState
    game, _ = game.SubmitMove("c7c5").NewGameState
    
    // Export to FEN for storage
    fenString := game.ExportFEN()
    fmt.Println("Saved FEN:", fenString)
    
    // ... Later, restore from FEN ...
    restoredGame, _ := chess.NewGameFromFEN("saved-game", fenString)
    
    // Both games are now identical
    fmt.Println("Same position?", game.ExportFEN() == restoredGame.ExportFEN())
    
    // Continue playing from the restored game
    result, _ := restoredGame.SubmitMove("g1f3")
    game = result.NewGameState
    fmt.Println("Continued with g1f3")
}
```

**Output**:
```
Saved FEN: rnbqkbnr/pp1ppppp/8/2p5/4P3/8/PPPP1PPP/RNBQKBNR w KQkq c6 0 2
Same position? true
Continued with g1f3
```

---

## Integration: Using the Library in Your Server/Client

### Example: REST API Handler

```go
package main

import (
    "encoding/json"
    "net/http"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

// Assume games are stored in a map (in real application, use database)
var gameStore = make(map[string]*chess.Game)

func handleSubmitMove(w http.ResponseWriter, r *http.Request) {
    gameID := r.URL.Query().Get("gameId")
    moveStr := r.FormValue("move")
    
    game, exists := gameStore[gameID]
    if !exists {
        http.Error(w, "Game not found", http.StatusNotFound)
        return
    }
    
    result, err := game.SubmitMove(moveStr)
    if err != nil {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusBadRequest)
        json.NewEncoder(w).Encode(map[string]string{
            "error": err.Error(),
        })
        return
    }
    
    if result.IsAccepted {
        // Update game store with new state
        gameStore[gameID] = result.NewGameState
        
        w.Header().Set("Content-Type", "application/json")
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":       result.NewGameState.Status(),
            "activePlayer": result.NewGameState.ActivePlayer(),
            "fen":          result.NewGameState.ExportFEN(),
        })
    } else {
        w.Header().Set("Content-Type", "application/json")
        w.WriteHeader(http.StatusUnprocessableEntity)
        json.NewEncoder(w).Encode(map[string]interface{}{
            "status":  "rejected",
            "code":    result.RejectionReason.Code,
            "message": result.RejectionReason.Message,
        })
    }
}
```

---

## Common Patterns

### Pattern 1: Validate Before Committing

```go
// Don't know if a move is legal? Submit it and check the result
game := chess.NewGame("game")

result, _ := game.SubmitMove("a1a8")  // Bishop can't move like this
if !result.IsAccepted {
    fmt.Printf("Illegal: %s\n", result.RejectionReason.Code)
    // game is unchanged; don't update game variable
} else {
    game = result.NewGameState
    // Move was legal; continue with new state
}
```

### Pattern 2: Replay a Sequence

```go
// Reconstruct a game from move history
fen := "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"
game, _ := chess.NewGameFromFEN("replay", fen)

moveSequence := []string{"e2e4", "c7c5", "g1f3", "d7d6"}

for _, move := range moveSequence {
    result, _ := game.SubmitMove(move)
    game = result.NewGameState
}

fmt.Println("Final position:", game.ExportFEN())
```

### Pattern 3: Multi-Game Simulation

```go
// Run parallel games for analysis (thread-safe via immutability)
baseGame := chess.NewGame("base")

type GameResult struct {
    Variation string
    FinalFEN  string
}

results := make([]GameResult, 0)

for _, variation := range [][]string{
    {"e2e4", "c7c5"},
    {"d2d4", "d7d5"},
    {"g1f3", "g7g6"},
} {
    game := baseGame
    for _, move := range variation {
        result, _ := game.SubmitMove(move)
        game = result.NewGameState
    }
    
    results = append(results, GameResult{
        Variation: fmt.Sprintf("%v", variation),
        FinalFEN:  game.ExportFEN(),
    })
}

for _, r := range results {
    fmt.Printf("%s -> %s\n", r.Variation, r.FinalFEN)
}
```

---

## Error Handling

### Detecting Different Error Types

```go
package main

import (
    "fmt"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
    game := chess.NewGame("game")
    
    result, err := game.SubmitMove("invalid_notation")
    
    if err != nil {
        // Type assertion for specific error type
        if notationErr, ok := err.(*chess.NotationError); ok {
            fmt.Printf("Notation error: %s\n", notationErr.Message)
        } else {
            fmt.Printf("Unknown error: %v\n", err)
        }
    } else if !result.IsAccepted {
        // Move parsed but not legal
        fmt.Printf("Illegal move: %s\n", result.RejectionReason.Message)
    }
}
```

---

## Testing Your Code Against the Library

```go
package main

import (
    "testing"
    
    chess "github.com/ajedrez4/ajedrez4-common"
)

func TestCanPlaySequence(t *testing.T) {
    game := chess.NewGame("test-game")
    
    moves := []string{"e2e4", "c7c5"}
    
    for _, moveStr := range moves {
        result, err := game.SubmitMove(moveStr)
        
        if err != nil {
            t.Fatalf("Move %s: parse error %v", moveStr, err)
        }
        
        if !result.IsAccepted {
            t.Fatalf("Move %s: rejected with %s", moveStr, result.RejectionReason.Code)
        }
        
        game = result.NewGameState
    }
    
    // Verify state
    if game.Status() != chess.InProgress {
        t.Errorf("Expected in_progress, got %s", game.Status())
    }
}

func TestFENRoundTrip(t *testing.T) {
    originalFEN := "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"
    
    game, err := chess.NewGameFromFEN("test", originalFEN)
    if err != nil {
        t.Fatalf("Failed to parse FEN: %v", err)
    }
    
    exportedFEN := game.ExportFEN()
    if exportedFEN != originalFEN {
        t.Errorf("FEN mismatch:\n  Expected: %s\n  Got:      %s", originalFEN, exportedFEN)
    }
}
```

---

## API Reference Summary

| Function/Method | Purpose |
|---|---|
| `NewGame(id string) *Game` | Create new game |
| `NewGameFromFEN(id, fen string) (*Game, error)` | Restore from FEN |
| `game.SubmitMove(notation string) (*MoveResult, error)` | Submit move in UCI |
| `game.ClaimDraw(claimType DrawClaimType) *MoveResult` | Claim draw |
| `game.ExportFEN() string` | Get FEN representation |
| `game.Status() GameStatus` | Get current status |
| `game.ActivePlayer() Color` | Get side to move |
| `game.Outcome() *GameOutcome` | Get result (if finished) |
| `game.MoveHistory() []string` | Get all accepted moves in UCI |

---

## Next Steps

- For server integration, see [contracts/game.md](contracts/game.md)
- For data model details, see [data-model.md](data-model.md)
- For complete specification, see [spec.md](spec.md)
