package contract_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// T024: move rejection with reason

func TestMoveRejectionNoPiece(t *testing.T) {
	g := domain.NewGame("reject-1")
	r := g.SubmitMove("e4e5") // nothing on e4 at start
	if r.IsAccepted {
		t.Error("move from empty square should be rejected")
	}
	if r.RejectionReason == nil {
		t.Fatal("rejection reason must be set")
	}
	if r.RejectionReason.Code != "no_piece_on_square" {
		t.Errorf("expected code no_piece_on_square, got %q", r.RejectionReason.Code)
	}
}

func TestMoveRejectionWrongColor(t *testing.T) {
	g := domain.NewGame("reject-2")
	r := g.SubmitMove("e7e5") // Black pawn but White to move
	if r.IsAccepted {
		t.Error("wrong color should be rejected")
	}
	if r.Status != domain.MoveOutOfTurn {
		t.Errorf("expected MoveOutOfTurn, got %q", r.Status)
	}
}

func TestMoveRejectionIllegal(t *testing.T) {
	g := domain.NewGame("reject-3")
	r := g.SubmitMove("e2e5") // pawn can't jump 3
	if r.IsAccepted {
		t.Error("pawn e2e5 should be rejected")
	}
	if r.RejectionReason == nil {
		t.Fatal("rejection reason must be set")
	}
	if r.RejectionReason.Code != "illegal_move" {
		t.Errorf("expected illegal_move, got %q", r.RejectionReason.Code)
	}
}

func TestMoveRejectionInvalidNotation(t *testing.T) {
	g := domain.NewGame("reject-4")
	r := g.SubmitMove("xyz")
	if r.IsAccepted {
		t.Error("invalid notation should be rejected")
	}
	if r.Status != domain.MoveInvalidNotation {
		t.Errorf("expected MoveInvalidNotation, got %q", r.Status)
	}
}

func TestMoveRejectionGameFinished(t *testing.T) {
	g := domain.NewGame("reject-5")
	r := g.Resign(domain.White)
	if !r.IsAccepted {
		t.Fatal("resign should be accepted")
	}
	finished := r.NewGameState
	r2 := finished.SubmitMove("e2e4")
	if r2.IsAccepted {
		t.Error("move on finished game should be rejected")
	}
	if r2.Status != domain.MoveGameAlreadyFinished {
		t.Errorf("expected MoveGameAlreadyFinished, got %q", r2.Status)
	}
}

func TestMoveRejectionMissingPromotion(t *testing.T) {
	// Verify that e7e8 parses without a promotion piece (promotion enforcement is at submit time)
	m, errCode := domain.ParseUCIMove("e7e8")
	if errCode != "" {
		t.Fatalf("ParseUCIMove(e7e8): unexpected error %q", errCode)
	}
	if m.PromotionPiece != nil {
		t.Error("e7e8 should have no promotion piece in parsed move")
	}
	// The missing_promotion rejection is covered in integration tests
}
