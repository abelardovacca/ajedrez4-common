package integration_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// T025: complete game flow with multiple moves

func TestGameFlowSimple(t *testing.T) {
	g := domain.NewGame("flow-1")

	moves := []string{"e2e4", "e7e5", "g1f3", "b8c6", "f1c4"}
	for _, m := range moves {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected: %v", m, r.RejectionReason)
		}
		g = r.NewGameState
	}

	if g.Status() != domain.InProgress {
		t.Errorf("expected InProgress after 5 moves, got %q", g.Status())
	}
	if g.ActivePlayer() != domain.Black {
		t.Error("Black should be active after 5 moves (White moved last)")
	}
	if len(g.MoveHistory()) != 5 {
		t.Errorf("expected 5 moves in history, got %d", len(g.MoveHistory()))
	}

	// Verify White knight is on f3
	nf3 := domain.Square{File: 5, Rank: 2}
	if p := g.Board().GetPiece(nf3); p.Type != domain.Knight || p.Color != domain.White {
		t.Errorf("f3 should have White Knight, got %v", p)
	}
}
