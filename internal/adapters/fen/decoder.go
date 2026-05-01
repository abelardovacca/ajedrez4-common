package fen

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ajedrez4/ajedrez4-common/internal/adapters/errors"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// Decode parses a FEN string into a BoardState.
// Returns an error if the FEN is malformed or represents an illegal position.
func Decode(fenString string) (domain.BoardState, error) {
	if err := Validate(fenString); err != nil {
		return domain.BoardState{}, err
	}

	parts := strings.Fields(fenString)
	var b domain.BoardState

	// 1. Piece placement
	ranks := strings.Split(parts[0], "/")
	for i, rankStr := range ranks {
		rank := 7 - i // FEN rank 8 = board rank 7 (index)
		file := 0
		for _, ch := range rankStr {
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
			} else {
				pt, ok := domain.PieceTypeFromRune(ch)
				if !ok {
					return domain.BoardState{}, errors.NewFENError("invalid_format",
						fmt.Sprintf("unexpected character %c in piece placement", ch))
				}
				color := domain.White
				if ch >= 'a' && ch <= 'z' {
					color = domain.Black
				}
				b.Squares[rank][file] = domain.Piece{Color: color, Type: pt}
				file++
			}
		}
	}

	// 2. Active color
	switch parts[1] {
	case "w":
		b.ActiveColor = domain.White
	case "b":
		b.ActiveColor = domain.Black
	default:
		return domain.BoardState{}, errors.NewFENError("invalid_format", "invalid active color: "+parts[1])
	}

	// 3. Castling rights
	for _, ch := range parts[2] {
		switch ch {
		case 'K':
			b.WhiteCastleKing = true
		case 'Q':
			b.WhiteCastleQueen = true
		case 'k':
			b.BlackCastleKing = true
		case 'q':
			b.BlackCastleQueen = true
		case '-':
			// no rights
		}
	}

	// 4. En passant target
	if parts[3] != "-" {
		sq, ok := domain.SquareFromString(parts[3])
		if !ok {
			return domain.BoardState{}, errors.NewFENError("invalid_format", "invalid en passant target: "+parts[3])
		}
		b.EnPassantTarget = &sq
	}

	// 5. Half-move clock
	hmc, err := strconv.Atoi(parts[4])
	if err != nil || hmc < 0 {
		return domain.BoardState{}, errors.NewFENError("invalid_format", "invalid half-move clock: "+parts[4])
	}
	b.HalfMoveClock = hmc

	// 6. Full-move number
	fmn, err := strconv.Atoi(parts[5])
	if err != nil || fmn < 1 {
		return domain.BoardState{}, errors.NewFENError("invalid_format", "invalid full-move number: "+parts[5])
	}
	b.FullMoveNumber = fmn

	return b, nil
}
