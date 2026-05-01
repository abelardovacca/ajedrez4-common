// Package main demonstrates draw claims for threefold repetition and 50-move rule.
package main

import (
	"fmt"

	chess "github.com/ajedrez4/ajedrez4-common"
)

func main() {
	// --- Threefold repetition demo ---
	game := chess.NewGame("draw-demo")

	// Oscillate knights to create a repeated position 3 times
	// g1f3, g8f6, f3g1, f6g8 — brings both knights back to starting squares
	oscillate := []string{"g1f3", "g8f6", "f3g1", "f6g8"}

	for rep := 0; rep < 3; rep++ {
		for _, m := range oscillate {
			r := game.SubmitMove(m)
			if !r.IsAccepted {
				fmt.Printf("Move %q rejected: %v\n", m, r.RejectionReason)
				return
			}
			game = r.NewGameState
		}
	}

	// Now try claiming threefold
	result := game.ClaimDraw(chess.DrawClaimThreefold)
	fmt.Printf("Threefold claim accepted: %v\n", result.IsAccepted)
	if result.DrawDecision != nil {
		fmt.Printf("Draw decision eligible: %v, reason: %s\n",
			result.DrawDecision.IsEligible, result.DrawDecision.Reason)
	}

	// --- 50-move rule demo ---
	// Start a K+R vs K endgame from FEN (halfmove clock near 100)
	game50, err := chess.NewGameFromFEN("fifty-demo", "8/8/4k3/8/8/3K4/5R2/8 w - - 99 100")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	// Make one non-pawn, non-capture move to reach 100 half-moves
	r := game50.SubmitMove("f2f3")
	if !r.IsAccepted {
		fmt.Println("Move rejected:", r.RejectionReason)
		return
	}
	game50 = r.NewGameState

	// Black makes a move
	r = game50.SubmitMove("e6e5")
	if !r.IsAccepted {
		fmt.Println("Move rejected:", r.RejectionReason)
		return
	}
	game50 = r.NewGameState

	// Now claim 50-move draw
	result50 := game50.ClaimDraw(chess.DrawClaimFiftyMove)
	fmt.Printf("50-move claim accepted: %v\n", result50.IsAccepted)
}
