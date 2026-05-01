package integration_test

import (
	"testing"

	chess "github.com/ajedrez4/ajedrez4-common"
	"github.com/ajedrez4/ajedrez4-common/test/fixtures"
)

// T065: export and restore complete flow

func TestExportRestoreFlow(t *testing.T) {
	// Play some moves
	g := chess.NewGame("export-1")
	for _, m := range []string{"e2e4", "e7e5", "g1f3"} {
		r := g.SubmitMove(m)
		if !r.IsAccepted {
			t.Fatalf("move %q rejected", m)
		}
		g = r.NewGameState
	}

	// Export FEN
	exportedFEN := g.ExportFEN()

	// Restore from FEN
	g2, err := chess.NewGameFromFEN("restored", exportedFEN)
	if err != nil {
		t.Fatalf("NewGameFromFEN failed: %v", err)
	}

	// Verify equivalent state
	if g2.ExportFEN() != exportedFEN {
		t.Errorf("restored FEN mismatch:\n  original:  %q\n  restored:  %q", exportedFEN, g2.ExportFEN())
	}
	if g2.ActivePlayer() != g.ActivePlayer() {
		t.Error("active player mismatch after restore")
	}

	// Both games can continue with the same next legal move
	cont := "b8c6"
	r1 := g.SubmitMove(cont)
	r2 := g2.SubmitMove(cont)
	if r1.IsAccepted != r2.IsAccepted {
		t.Errorf("move %q accepted=%v in original, accepted=%v in restored", cont, r1.IsAccepted, r2.IsAccepted)
	}
}

func TestFENRoundTripCastling(t *testing.T) {
	g, err := chess.NewGameFromFEN("castle-roundtrip", fixtures.CastlingFEN)
	if err != nil {
		t.Fatalf("NewGameFromFEN: %v", err)
	}
	exported := g.ExportFEN()
	if exported != fixtures.CastlingFEN {
		t.Errorf("castling FEN round-trip:\n  got:  %q\n  want: %q", exported, fixtures.CastlingFEN)
	}
}
