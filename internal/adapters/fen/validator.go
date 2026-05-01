package fen

import (
	"strconv"
	"strings"

	"github.com/ajedrez4/ajedrez4-common/internal/adapters/errors"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// Validate checks that a FEN string is syntactically and semantically valid.
// Returns nil on success, *errors.FENError on failure.
func Validate(fenString string) error {
	parts := strings.Fields(fenString)
	if len(parts) != 6 {
		return errors.NewFENError("invalid_format",
			"FEN must have 6 space-separated fields, got "+strconv.Itoa(len(parts)))
	}

	// Validate piece placement
	ranks := strings.Split(parts[0], "/")
	if len(ranks) != 8 {
		return errors.NewFENError("invalid_format", "piece placement must have 8 ranks")
	}

	whiteKings, blackKings := 0, 0
	for i, rankStr := range ranks {
		file := 0
		for _, ch := range rankStr {
			if ch >= '1' && ch <= '8' {
				file += int(ch - '0')
			} else {
				_, ok := domain.PieceTypeFromRune(ch)
				if !ok {
					return errors.NewFENError("invalid_format",
						"invalid piece character in FEN: "+string(ch))
				}
				if ch == 'K' {
					whiteKings++
				}
				if ch == 'k' {
					blackKings++
				}
				file++
			}
		}
		if file != 8 {
			return errors.NewFENError("invalid_format",
				"rank "+strconv.Itoa(8-i)+" does not sum to 8 files")
		}
	}

	// Validate king counts
	if whiteKings != 1 {
		return errors.NewFENError("missing_king", "position must have exactly one white king")
	}
	if blackKings != 1 {
		return errors.NewFENError("missing_king", "position must have exactly one black king")
	}

	// Validate active color
	if parts[1] != "w" && parts[1] != "b" {
		return errors.NewFENError("invalid_format", "active color must be 'w' or 'b'")
	}

	// Validate castling rights (any combination of K, Q, k, q, or "-")
	if parts[2] != "-" {
		for _, ch := range parts[2] {
			if ch != 'K' && ch != 'Q' && ch != 'k' && ch != 'q' {
				return errors.NewFENError("invalid_format", "invalid castling rights character: "+string(ch))
			}
		}
	}

	// Validate en passant target
	if parts[3] != "-" {
		_, ok := domain.SquareFromString(parts[3])
		if !ok {
			return errors.NewFENError("invalid_format", "invalid en passant target: "+parts[3])
		}
		// En passant target must be on rank 3 or 6 (the rank a pawn would be captured through)
		epRank := int(parts[3][1] - '1')
		if epRank != 2 && epRank != 5 {
			return errors.NewFENError("invalid_format",
				"en passant target must be on rank 3 or 6, got: "+parts[3])
		}
	}

	// Validate half-move clock
	hmc, err := strconv.Atoi(parts[4])
	if err != nil || hmc < 0 {
		return errors.NewFENError("invalid_format", "invalid half-move clock: "+parts[4])
	}

	// Validate full-move number
	fmn, err := strconv.Atoi(parts[5])
	if err != nil || fmn < 1 {
		return errors.NewFENError("invalid_format", "invalid full-move number (must be >= 1): "+parts[5])
	}

	return nil
}
