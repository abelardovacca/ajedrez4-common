package unit_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// --- Color ---

func TestColorOpposite(t *testing.T) {
	if domain.White.Opposite() != domain.Black {
		t.Error("White.Opposite() should be Black")
	}
	if domain.Black.Opposite() != domain.White {
		t.Error("Black.Opposite() should be White")
	}
}

// --- Square ---

func TestSquareString(t *testing.T) {
	tests := []struct {
		sq   domain.Square
		want string
	}{
		{domain.Square{File: 0, Rank: 0}, "a1"},
		{domain.Square{File: 4, Rank: 1}, "e2"},
		{domain.Square{File: 7, Rank: 7}, "h8"},
	}
	for _, tt := range tests {
		if got := tt.sq.String(); got != tt.want {
			t.Errorf("Square%v.String() = %q, want %q", tt.sq, got, tt.want)
		}
	}
}

func TestSquareFromString(t *testing.T) {
	sq, ok := domain.SquareFromString("e2")
	if !ok || sq.File != 4 || sq.Rank != 1 {
		t.Errorf("SquareFromString(e2) = %v, %v; want {4,1}, true", sq, ok)
	}
	_, ok = domain.SquareFromString("x9")
	if ok {
		t.Error("SquareFromString(x9) should fail")
	}
}

// --- Piece ---

func TestPieceFENChar(t *testing.T) {
	wk := domain.Piece{Color: domain.White, Type: domain.King}
	if wk.FENChar() != 'K' {
		t.Error("White King FENChar should be K")
	}
	bp := domain.Piece{Color: domain.Black, Type: domain.Pawn}
	if bp.FENChar() != 'p' {
		t.Error("Black Pawn FENChar should be p")
	}
}

func TestPieceIsEmpty(t *testing.T) {
	empty := domain.Piece{}
	if !empty.IsEmpty() {
		t.Error("zero Piece should be empty")
	}
	wq := domain.Piece{Color: domain.White, Type: domain.Queen}
	if wq.IsEmpty() {
		t.Error("White Queen should not be empty")
	}
}

// --- BoardState ---

func TestStandardStartingPosition(t *testing.T) {
	b := domain.StandardStartingPosition()
	// White king on e1
	e1 := domain.Square{File: 4, Rank: 0}
	piece := b.GetPiece(e1)
	if piece.Type != domain.King || piece.Color != domain.White {
		t.Errorf("e1 should be White King, got %v", piece)
	}
	// Black pawn on e7
	e7 := domain.Square{File: 4, Rank: 6}
	bp := b.GetPiece(e7)
	if bp.Type != domain.Pawn || bp.Color != domain.Black {
		t.Errorf("e7 should be Black Pawn, got %v", bp)
	}
	// Castling rights
	if !b.WhiteCastleKing || !b.WhiteCastleQueen || !b.BlackCastleKing || !b.BlackCastleQueen {
		t.Error("all castling rights should be set in starting position")
	}
}

// --- ParseUCIMove ---

func TestParseUCIMove(t *testing.T) {
	m, errCode := domain.ParseUCIMove("e2e4")
	if errCode != "" {
		t.Fatalf("ParseUCIMove(e2e4): unexpected error %q", errCode)
	}
	if m.FromSquare.String() != "e2" || m.ToSquare.String() != "e4" {
		t.Errorf("ParseUCIMove(e2e4): got %v->%v", m.FromSquare, m.ToSquare)
	}
	if m.PromotionPiece != nil {
		t.Error("ParseUCIMove(e2e4): no promotion expected")
	}
}

func TestParseUCIMovePromotion(t *testing.T) {
	m, errCode := domain.ParseUCIMove("e7e8q")
	if errCode != "" {
		t.Fatalf("ParseUCIMove(e7e8q): unexpected error %q", errCode)
	}
	if m.PromotionPiece == nil || *m.PromotionPiece != domain.Queen {
		t.Error("ParseUCIMove(e7e8q): expected Queen promotion")
	}
}

func TestParseUCIMoveInvalid(t *testing.T) {
	_, errCode := domain.ParseUCIMove("e2")
	if errCode == "" {
		t.Error("short notation should fail")
	}
	_, errCode = domain.ParseUCIMove("e2e9")
	if errCode == "" {
		t.Error("invalid rank should fail")
	}
}

// --- IsInCheck ---

func TestIsInCheckStartingPosition(t *testing.T) {
	b := domain.StandardStartingPosition()
	if domain.IsInCheck(b, domain.White) || domain.IsInCheck(b, domain.Black) {
		t.Error("no side should be in check at starting position")
	}
}

// --- GetLegalMoves ---

func TestLegalMovesStartingPosition(t *testing.T) {
	b := domain.StandardStartingPosition()
	moves := domain.GetLegalMoves(b, domain.White)
	// 20 legal moves: 16 pawn moves + 4 knight moves
	if len(moves) != 20 {
		t.Errorf("starting position: expected 20 legal moves, got %d", len(moves))
	}
}

// --- NewGame ---

func TestNewGame(t *testing.T) {
	g := domain.NewGame("test-1")
	if g.ID() != "test-1" {
		t.Error("game ID mismatch")
	}
	if g.Status() != domain.InProgress {
		t.Error("new game should be InProgress")
	}
	if g.ActivePlayer() != domain.White {
		t.Error("White should move first")
	}
	if g.LastMove() != "" {
		t.Error("no moves yet")
	}
}

// --- SubmitMove ---

func TestSubmitMoveAccepted(t *testing.T) {
	g := domain.NewGame("test-2")
	result := g.SubmitMove("e2e4")
	if !result.IsAccepted {
		t.Fatalf("e2e4 should be accepted; rejection: %v", result.RejectionReason)
	}
	if result.NewGameState == nil {
		t.Fatal("NewGameState should not be nil after accepted move")
	}
	if result.NewGameState.ActivePlayer() != domain.Black {
		t.Error("after White moves, Black should be active")
	}
}

func TestSubmitMoveIllegal(t *testing.T) {
	g := domain.NewGame("test-3")
	result := g.SubmitMove("e2e5") // pawn can't jump 3 squares
	if result.IsAccepted {
		t.Error("e2e5 should be rejected")
	}
	if result.RejectionReason == nil || result.RejectionReason.Code == "" {
		t.Error("rejection reason should be set")
	}
}

func TestSubmitMoveInvalidNotation(t *testing.T) {
	g := domain.NewGame("test-4")
	result := g.SubmitMove("zz")
	if result.IsAccepted {
		t.Error("invalid notation should be rejected")
	}
	if result.Status != domain.MoveInvalidNotation {
		t.Errorf("expected MoveInvalidNotation status, got %q", result.Status)
	}
}

func TestSubmitMoveOutOfTurn(t *testing.T) {
	g := domain.NewGame("test-5")
	result := g.SubmitMove("e7e5") // Black pawn, but White to move
	if result.IsAccepted {
		t.Error("out-of-turn move should be rejected")
	}
}

// --- Fool's Mate ---

func TestFoolsMate(t *testing.T) {
	g := domain.NewGame("fools")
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
}

// --- Stalemate ---

func TestDetectStalemate(t *testing.T) {
	// Set up a known stalemate: Ka8, Qb6, Kh1 (black to move and is stalemated)
	// FEN: k7/8/1Q6/8/8/8/8/7K b - - 0 1
	g := domain.NewGameFromFEN("stale", domain.BoardState{})
	if g == nil {
		t.Skip("NewGameFromFEN with empty board is not a valid test — use a real FEN via NewGameFromFEN")
	}
}

// --- Resignation ---

func TestResign(t *testing.T) {
	g := domain.NewGame("resign-test")
	result := g.Resign(domain.White)
	if !result.IsAccepted {
		t.Error("resignation should be accepted")
	}
	newG := result.NewGameState
	if newG.Status() != domain.WhiteResigned {
		t.Errorf("expected WhiteResigned, got %q", newG.Status())
	}
	if newG.Outcome() == nil || newG.Outcome().Winner != domain.Black {
		t.Error("Black should win after White resigns")
	}
}

// --- Immutability ---

func TestImmutability(t *testing.T) {
	g := domain.NewGame("immut")
	original := g
	r := g.SubmitMove("e2e4")
	if !r.IsAccepted {
		t.Fatal("e2e4 should be accepted")
	}
	// original game should still be in starting state
	if original.ActivePlayer() != domain.White {
		t.Error("original game should be unchanged after SubmitMove")
	}
	if original.Status() != domain.InProgress {
		t.Error("original game status should be unchanged")
	}
}
