// Package main demonstrates FEN export and import for game persistence.
package main

import (
	"fmt"

	chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
	// Create a game and play some moves
	game := chess.NewGame("persist-demo")
	for _, m := range []string{"e2e4", "e7e5", "d2d4", "d7d5"} {
		r := game.SubmitMove(m)
		if !r.IsAccepted {
			panic("move rejected: " + r.RejectionReason.Code)
		}
		game = r.NewGameState
	}

	// Export game state as FEN
	fenString := game.ExportFEN()
	fmt.Println("Exported FEN:", fenString)

	// Restore the game from FEN
	restoredGame, err := chess.NewGameFromFEN("restored-game", fenString)
	if err != nil {
		fmt.Println("Failed to restore game:", err)
		return
	}

	fmt.Println("Restored FEN:", restoredGame.ExportFEN())
	fmt.Println("States match:", fenString == restoredGame.ExportFEN())
	fmt.Println("Active player:", restoredGame.ActivePlayer())
}
