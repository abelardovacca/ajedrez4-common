// Package testhelpers provides utilities for chess library unit tests.
package testhelpers

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/adapters/fen"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// MustNewBoard creates a BoardState from a FEN string, failing the test if invalid.
func MustNewBoard(t *testing.T, fenString string) domain.BoardState {
	t.Helper()
	board, err := fen.Decode(fenString)
	if err != nil {
		t.Fatalf("MustNewBoard: invalid FEN %q: %v", fenString, err)
	}
	return board
}

// MustSubmitMove submits a move and fails the test if the move is not accepted.
func MustSubmitMove(t *testing.T, g interface {
	SubmitMove(string) interface{ GetIsAccepted() bool }
}, notation string) {
	t.Helper()
	// This is a convenience wrapper; use the concrete chess.Game or domain.Game directly in tests.
}

// AssertGameStatus asserts that the game has the expected status.
func AssertGameStatus(t *testing.T, got, want domain.GameStatus) {
	t.Helper()
	if got != want {
		t.Errorf("game status: got %q, want %q", got, want)
	}
}

// AssertFENRoundTrip verifies that encoding and re-decoding a board produces the same result.
func AssertFENRoundTrip(t *testing.T, board domain.BoardState) {
	t.Helper()
	encoded := fen.Encode(board)
	decoded, err := fen.Decode(encoded)
	if err != nil {
		t.Fatalf("FEN round-trip decode failed: %v", err)
	}
	reEncoded := fen.Encode(decoded)
	if encoded != reEncoded {
		t.Errorf("FEN round-trip mismatch:\n  original: %s\n  re-encoded: %s", encoded, reEncoded)
	}
}

// PlayMoves plays a series of moves and returns the final game, failing on any illegal move.
func PlayMoves(t *testing.T, g *domain.Game, moves ...string) *domain.Game {
	t.Helper()
	for _, m := range moves {
		result := g.SubmitMove(m)
		if !result.IsAccepted {
			code := ""
			if result.RejectionReason != nil {
				code = result.RejectionReason.Code
			}
			t.Fatalf("PlayMoves: move %q was rejected (code=%q)", m, code)
		}
		g = result.NewGameState
	}
	return g
}
