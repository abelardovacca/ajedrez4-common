// Package main demonstrates basic chess game creation and move submission.
package main

import (
	"fmt"

	chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
	// Create a new chess game
	game := chess.NewGame("example-game-1")

	fmt.Println("Starting FEN:", game.ExportFEN())
	fmt.Println("Active player:", game.ActivePlayer())

	// Play the first 5 moves of the Ruy Lopez opening
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1b5"}

	for _, notation := range moves {
		result := game.SubmitMove(notation)
		if !result.IsAccepted {
			fmt.Printf("Move %q rejected: %s\n", notation, result.RejectionReason.Code)
			return
		}
		game = result.NewGameState
		fmt.Printf("Move %q accepted. Active: %v\n", notation, game.ActivePlayer())
	}

	fmt.Println("\nAfter 5 moves:")
	fmt.Println("FEN:", game.ExportFEN())
	fmt.Println("Status:", game.Status())
	fmt.Println("Move history:", game.MoveHistory())

	// Attempt an illegal move
	result := game.SubmitMove("a8a1")
	if !result.IsAccepted {
		fmt.Printf("\nIllegal move rejected with code: %s\n", result.RejectionReason.Code)
	}
}
