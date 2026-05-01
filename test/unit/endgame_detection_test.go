package unit_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/adapters/fen"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
	"github.com/ajedrez4/ajedrez4-common/test/fixtures"
)

// T039: checkmate detection

func TestCheckmateDetection_FoolsMate(t *testing.T) {
	board, err := fen.Decode(fixtures.FoolsMateFEN)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// In fool's mate FEN, white is to move and is in checkmate
	if !domain.IsCheckmate(board, domain.White) {
		t.Error("should detect checkmate for White in fool's mate position")
	}
	if domain.IsCheckmate(board, domain.Black) {
		t.Error("Black should not be in checkmate")
	}
}

func TestCheckmateDetection_NotCheckmate(t *testing.T) {
	board := domain.StandardStartingPosition()
	if domain.IsCheckmate(board, domain.White) || domain.IsCheckmate(board, domain.Black) {
		t.Error("starting position is not checkmate")
	}
}

// T040: stalemate detection

func TestStalemateDetection(t *testing.T) {
	board, err := fen.Decode(fixtures.StalemateFEN)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	// StalemateFEN: Black to move, is stalemated
	if !domain.IsStalemate(board, domain.Black) {
		t.Error("should detect stalemate for Black")
	}
	if domain.IsStalemate(board, domain.White) {
		t.Error("White should not be in stalemate")
	}
}

// T041: insufficient material

func TestInsufficientMaterialKvK(t *testing.T) {
	board, err := fen.Decode(fixtures.KvKFEN)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !domain.IsInsufficientMaterial(board) {
		t.Error("K vs K should be insufficient material")
	}
}

func TestInsufficientMaterialKBvK(t *testing.T) {
	board, err := fen.Decode(fixtures.KBvKFEN)
	if err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !domain.IsInsufficientMaterial(board) {
		t.Error("K+B vs K should be insufficient material")
	}
}

func TestSufficientMaterialStartingPosition(t *testing.T) {
	board := domain.StandardStartingPosition()
	if domain.IsInsufficientMaterial(board) {
		t.Error("starting position should have sufficient material")
	}
}

// T042: threefold repetition eligibility

func TestThreefoldEligibility(t *testing.T) {
	history := []string{"pos1", "pos2", "pos1", "pos2", "pos1"}
	if !domain.IsThreefoldEligible(history, "pos1") {
		t.Error("pos1 appears 5 times, should be eligible")
	}
	if domain.IsThreefoldEligible(history, "pos2") {
		// pos2 appears twice — not 3 times
		t.Error("pos2 appears only 2 times, should not be eligible")
	}
}

// T043: 50-move rule eligibility

func TestFiftyMoveRule(t *testing.T) {
	if !domain.IsFiftyMoveEligible(100) {
		t.Error("halfmove clock 100 should be eligible")
	}
	if !domain.IsFiftyMoveEligible(150) {
		t.Error("halfmove clock 150 should be eligible")
	}
	if domain.IsFiftyMoveEligible(99) {
		t.Error("halfmove clock 99 should not yet be eligible")
	}
}
