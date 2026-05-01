package unit_test

import (
	"testing"

	chess "github.com/ajedrez4/ajedrez4-common"
	"github.com/ajedrez4/ajedrez4-common/test/fixtures"
)

func TestPublicAPINewGame(t *testing.T) {
	g := chess.NewGame("api-test")
	if g.ID() != "api-test" {
		t.Error("ID mismatch")
	}
	if g.Status() != chess.InProgress {
		t.Error("new game should be InProgress")
	}
	if g.ActivePlayer() != chess.White {
		t.Error("White moves first")
	}
}

func TestPublicAPISubmitMove(t *testing.T) {
	g := chess.NewGame("api-move")
	r := g.SubmitMove("e2e4")
	if !r.IsAccepted {
		t.Fatalf("e2e4 should be accepted; rejection: %v", r.RejectionReason)
	}
	if r.NewGameState == nil {
		t.Fatal("NewGameState must not be nil")
	}
	if r.NewGameState.ActivePlayer() != chess.Black {
		t.Error("after White moves, Black is active")
	}
}

func TestPublicAPIExportFEN(t *testing.T) {
	g := chess.NewGame("fen-export")
	exported := g.ExportFEN()
	if exported != fixtures.StartingFEN {
		t.Errorf("ExportFEN starting position:\n  got:  %q\n  want: %q", exported, fixtures.StartingFEN)
	}
}

func TestPublicAPINewGameFromFEN(t *testing.T) {
	g, err := chess.NewGameFromFEN("from-fen", fixtures.CastlingFEN)
	if err != nil {
		t.Fatalf("NewGameFromFEN failed: %v", err)
	}
	if g.ExportFEN() != fixtures.CastlingFEN {
		t.Errorf("NewGameFromFEN round-trip:\n  got:  %q\n  want: %q", g.ExportFEN(), fixtures.CastlingFEN)
	}
}

func TestPublicAPIResign(t *testing.T) {
	g := chess.NewGame("resign")
	r := g.Resign(chess.White)
	if !r.IsAccepted {
		t.Fatal("resignation should be accepted")
	}
	if r.NewGameState.Status() != chess.WhiteResigned {
		t.Errorf("expected WhiteResigned, got %q", r.NewGameState.Status())
	}
}

func TestPublicAPIFoolsMate(t *testing.T) {
	g := chess.NewGame("fools-api")
	for _, m := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected", m)
		}
		g = r.NewGameState
	}
	if g.Status() != chess.WhiteCheckmate {
		t.Errorf("expected WhiteCheckmate, got %q", g.Status())
	}
}
