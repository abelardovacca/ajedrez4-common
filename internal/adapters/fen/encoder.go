// Package fen provides FEN (Forsyth–Edwards Notation) encoding and decoding
// for chess board states. FEN is the standard format for persisting and
// transmitting chess positions.
package fen

import (
	"fmt"
	"strings"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// Encode converts a BoardState into its FEN string representation.
// The FEN string has 6 fields: piece placement, active color, castling rights,
// en passant target, half-move clock, and full-move number.
func Encode(b domain.BoardState) string {
	parts := make([]string, 6)

	// 1. Piece placement (rank 8 first, rank 1 last)
	var rows []string
	for rank := 7; rank >= 0; rank-- {
		row := ""
		empty := 0
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.IsEmpty() {
				empty++
			} else {
				if empty > 0 {
					row += fmt.Sprintf("%d", empty)
					empty = 0
				}
				row += string(p.FENChar())
			}
		}
		if empty > 0 {
			row += fmt.Sprintf("%d", empty)
		}
		rows = append(rows, row)
	}
	parts[0] = strings.Join(rows, "/")

	// 2. Active color
	if b.ActiveColor == domain.White {
		parts[1] = "w"
	} else {
		parts[1] = "b"
	}

	// 3. Castling rights
	castling := ""
	if b.WhiteCastleKing {
		castling += "K"
	}
	if b.WhiteCastleQueen {
		castling += "Q"
	}
	if b.BlackCastleKing {
		castling += "k"
	}
	if b.BlackCastleQueen {
		castling += "q"
	}
	if castling == "" {
		castling = "-"
	}
	parts[2] = castling

	// 4. En passant target
	if b.EnPassantTarget != nil {
		parts[3] = b.EnPassantTarget.String()
	} else {
		parts[3] = "-"
	}

	// 5. Half-move clock
	parts[4] = fmt.Sprintf("%d", b.HalfMoveClock)

	// 6. Full-move number
	parts[5] = fmt.Sprintf("%d", b.FullMoveNumber)

	return strings.Join(parts, " ")
}
