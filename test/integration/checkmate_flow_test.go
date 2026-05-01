package integration_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// T046: checkmate flow

func TestCheckmateFlow_FoolsMate(t *testing.T) {
	g := domain.NewGame("checkmate-flow")
	moves := []string{"f2f3", "e7e5", "g2g4", "d8h4"}
	for _, m := range moves {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected: %v", m, r.RejectionReason)
		}
		g = r.NewGameState
	}
	if g.Status() != domain.WhiteCheckmate {
		t.Errorf("expected WhiteCheckmate, got %q", g.Status())
	}
	if g.Status().IsTerminal() == false {
		t.Error("checkmate status should be terminal")
	}
	// No more moves accepted
	r := g.SubmitMove("e2e4")
	if r.IsAccepted {
		t.Error("no move should be accepted after checkmate")
	}
	if r.Status != domain.MoveGameAlreadyFinished {
		t.Errorf("expected MoveGameAlreadyFinished, got %q", r.Status)
	}
}
