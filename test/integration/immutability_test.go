package integration_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// T026: immutability guarantee

func TestImmutabilityAfterMove(t *testing.T) {
	g := domain.NewGame("immut-1")

	// Capture original state
	origStatus := g.Status()
	origActive := g.ActivePlayer()
	origHistory := g.MoveHistory()
	origE2 := g.Board().GetPiece(domain.Square{File: 4, Rank: 1})

	// Submit a move
	r := g.SubmitMove("e2e4")
	if !r.IsAccepted {
		t.Fatalf("e2e4 should be accepted")
	}

	// Original game must be unchanged
	if g.Status() != origStatus {
		t.Error("original game status changed after SubmitMove")
	}
	if g.ActivePlayer() != origActive {
		t.Error("original active player changed after SubmitMove")
	}
	if len(g.MoveHistory()) != len(origHistory) {
		t.Error("original move history changed after SubmitMove")
	}
	if p := g.Board().GetPiece(domain.Square{File: 4, Rank: 1}); p != origE2 {
		t.Error("original board changed after SubmitMove")
	}

	// New state must reflect the move
	ng := r.NewGameState
	if ng.ActivePlayer() == origActive {
		t.Error("new game should have different active player")
	}
	if len(ng.MoveHistory()) != 1 {
		t.Error("new game should have 1 move in history")
	}
}

func TestImmutabilityChained(t *testing.T) {
	g0 := domain.NewGame("chain-immut")

	r1 := g0.SubmitMove("e2e4")
	if !r1.IsAccepted {
		t.Fatal("e2e4 rejected")
	}
	g1 := r1.NewGameState

	r2 := g1.SubmitMove("e7e5")
	if !r2.IsAccepted {
		t.Fatal("e7e5 rejected")
	}
	g2 := r2.NewGameState

	// g0 unchanged
	if g0.ActivePlayer() != domain.White {
		t.Error("g0 active player should still be White")
	}
	// g1 unchanged
	if g1.ActivePlayer() != domain.Black {
		t.Error("g1 active player should still be Black")
	}
	// g2 has both moves
	if len(g2.MoveHistory()) != 2 {
		t.Errorf("g2 should have 2 moves, got %d", len(g2.MoveHistory()))
	}
}
