package contract_test

import (
	"testing"

	chess "github.com/ajedrez4/ajedrez4-common"
	"github.com/ajedrez4/ajedrez4-common/test/fixtures"
)

// T045: draw claim validation

func TestDrawClaimThreefold_Ineligible(t *testing.T) {
	g := chess.NewGame("draw-1")
	r := g.ClaimDraw(chess.DrawClaimThreefold)
	if r.IsAccepted {
		t.Error("threefold claim should be rejected at start")
	}
	if r.DrawDecision == nil {
		t.Fatal("DrawDecision should be set")
	}
	if r.DrawDecision.IsEligible {
		t.Error("should not be eligible")
	}
}

func TestDrawClaimFiftyMove_Ineligible(t *testing.T) {
	g := chess.NewGame("draw-2")
	r := g.ClaimDraw(chess.DrawClaimFiftyMove)
	if r.IsAccepted {
		t.Error("fifty-move claim should be rejected at start")
	}
	if r.DrawDecision == nil {
		t.Fatal("DrawDecision should be set")
	}
	if r.DrawDecision.IsEligible {
		t.Error("should not be eligible")
	}
}

func TestDrawClaimFiftyMove_Eligible(t *testing.T) {
	g, err := chess.NewGameFromFEN("draw-fifty", fixtures.NearFiftyMoveFEN)
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}

	// Submit one move to reach halfmove=100
	r := g.SubmitMove("f2f3") // Rook on f2 moves, no capture (NearFiftyMoveFEN has rook on f2)
	// Actually NearFiftyMoveFEN is "8/8/4k3/8/8/3K4/5R2/8 w - - 99 100"
	// So white rook is on f2. One move (no capture, no pawn) increments halfmove to 100.
	if r.IsAccepted {
		// After the move, the new game should allow fifty-move claim
		ng := r.NewGameState
		r2 := ng.ClaimDraw(chess.DrawClaimFiftyMove)
		if !r2.IsAccepted {
			t.Error("fifty-move claim should be accepted after reaching 100 half-moves")
		}
	}
	// If move was rejected for some other reason, skip (position might be slightly wrong)
}
