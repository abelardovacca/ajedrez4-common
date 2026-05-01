package unit_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/adapters/fen"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
	"github.com/ajedrez4/ajedrez4-common/test/fixtures"
)

func TestFENEncodeDecode_StartingPosition(t *testing.T) {
	board := domain.StandardStartingPosition()
	encoded := fen.Encode(board)
	if encoded != fixtures.StartingFEN {
		t.Errorf("Encode starting position:\n  got:  %q\n  want: %q", encoded, fixtures.StartingFEN)
	}
	decoded, err := fen.Decode(encoded)
	if err != nil {
		t.Fatalf("Decode starting FEN failed: %v", err)
	}
	reEncoded := fen.Encode(decoded)
	if reEncoded != encoded {
		t.Errorf("FEN round-trip mismatch:\n  original:   %q\n  re-encoded: %q", encoded, reEncoded)
	}
}

func TestFENDecodeAllFixtures(t *testing.T) {
	fens := []string{
		fixtures.StartingFEN,
		fixtures.E4FEN,
		fixtures.EnPassantFEN,
		fixtures.CastlingFEN,
		fixtures.NearFiftyMoveFEN,
		fixtures.KvKFEN,
		fixtures.KBvKFEN,
	}
	for _, f := range fens {
		_, err := fen.Decode(f)
		if err != nil {
			t.Errorf("Decode(%q) failed: %v", f, err)
		}
	}
}

func TestFENValidateInvalid(t *testing.T) {
	invalid := []string{
		"",
		"not a fen",
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq -",     // only 5 fields
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQNBNR w KQkq - 0 1", // missing white king (N instead of K)
		"rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR x KQkq - 0 1", // invalid active color
	}
	for _, f := range invalid {
		if err := fen.Validate(f); err == nil {
			t.Errorf("Validate(%q) should have failed but didn't", f)
		}
	}
}

func TestFENEnPassantRoundTrip(t *testing.T) {
	board, err := fen.Decode(fixtures.EnPassantFEN)
	if err != nil {
		t.Fatalf("decode en passant FEN: %v", err)
	}
	if board.EnPassantTarget == nil {
		t.Fatal("en passant target should be set")
	}
	if board.EnPassantTarget.String() != "d6" {
		t.Errorf("en passant target: got %q, want d6", board.EnPassantTarget.String())
	}
	reEncoded := fen.Encode(board)
	if reEncoded != fixtures.EnPassantFEN {
		t.Errorf("en passant FEN round-trip:\n  got:  %q\n  want: %q", reEncoded, fixtures.EnPassantFEN)
	}
}
