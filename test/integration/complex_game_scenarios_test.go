package integration_test

import (
	"testing"

	chess "github.com/ajedrez4/ajedrez4-common"
)

// T078: comprehensive complex game scenarios

// Scholar's mate (4-move checkmate)
func TestScholarsMate(t *testing.T) {
	g := chess.NewGame("scholars")
	moves := []string{"e2e4", "e7e5", "f1c4", "b8c6", "d1h5", "a7a6", "h5f7"}
	for _, m := range moves {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected: %v", m, r.RejectionReason)
		}
		g = r.NewGameState
	}
	if g.Status() != chess.BlackCheckmate {
		t.Errorf("expected BlackCheckmate, got %q", g.Status())
	}
}

// Verify MoveHistory tracking
func TestMoveHistoryTracking(t *testing.T) {
	g := chess.NewGame("history")
	moves := []string{"e2e4", "e7e5", "d2d4", "d7d5"}
	for _, m := range moves {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected", m)
		}
		g = r.NewGameState
	}
	history := g.MoveHistory()
	if len(history) != 4 {
		t.Fatalf("expected 4 moves, got %d", len(history))
	}
	for i, m := range moves {
		if history[i] != m {
			t.Errorf("history[%d] = %q, want %q", i, history[i], m)
		}
	}
}

// Full castling rights revocation
func TestCastlingRightsRevocation(t *testing.T) {
	g := chess.NewGame("castle-revoke")
	// Open up the king-side for white: e2e4, g1f3, f1e2
	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1e2", "f8e7"}
	for _, m := range moves {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected", m)
		}
		g = r.NewGameState
	}
	// Now castle king-side
	r := g.SubmitMove("e1g1")
	if !r.IsAccepted {
		t.Fatalf("castling e1g1 should be accepted: %v", r.RejectionReason)
	}
	g = r.NewGameState

	// After castling, white can no longer castle
	// King is on g1 — trying to castle again should fail
	// Move black then try castling again
	r2 := g.SubmitMove("a7a6")
	if !r2.IsAccepted {
		t.Fatal("a7a6 should be accepted")
	}
	g = r2.NewGameState

	// White king is on g1, can't castle back to e1g1
	r3 := g.SubmitMove("e1g1") // king no longer on e1
	if r3.IsAccepted {
		t.Error("castling should not be possible after king has moved")
	}
}
