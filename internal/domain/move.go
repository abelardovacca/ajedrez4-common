package domain

// Move represents a parsed move command from a caller.
// FromSquare and ToSquare are populated from UCI notation.
// PromotionPiece is non-nil only for pawn promotions.
type Move struct {
	FromSquare     Square
	ToSquare       Square
	PromotionPiece *PieceType // Non-nil iff pawn promotion
}

// DrawClaimType identifies which draw condition the caller is claiming.
type DrawClaimType string

const (
	DrawClaimThreefold DrawClaimType = "threefold_repetition"
	DrawClaimFiftyMove DrawClaimType = "fifty_move_rule"
)

// ParseUCIMove parses a UCI coordinate notation string into a Move.
// Valid formats: "e2e4", "e7e8q", "e7e8=Q"
// Returns the Move and nil error on success.
// Returns a non-nil error string on failure (not a Go error to avoid import cycle).
func ParseUCIMove(notation string) (Move, string) {
	// Strip optional "=" before promotion character
	clean := notation
	if len(clean) == 6 && clean[4] == '=' {
		clean = clean[:4] + string(clean[5])
	}

	// Must be exactly 4 or 5 characters
	if len(clean) < 4 || len(clean) > 5 {
		return Move{}, "invalid_notation"
	}

	from, ok := SquareFromString(clean[0:2])
	if !ok {
		return Move{}, "invalid_notation"
	}
	to, ok := SquareFromString(clean[2:4])
	if !ok {
		return Move{}, "invalid_notation"
	}

	// Lowercase check: all move chars must be lowercase
	for i := 0; i < 4; i++ {
		c := clean[i]
		if c >= 'A' && c <= 'Z' {
			return Move{}, "invalid_notation"
		}
	}

	var promo *PieceType
	if len(clean) == 5 {
		pt, ok := PromotionPieceFromRune(rune(clean[4]))
		if !ok {
			return Move{}, "invalid_notation"
		}
		promo = &pt
	}

	return Move{FromSquare: from, ToSquare: to, PromotionPiece: promo}, ""
}

// UCIString returns the UCI notation string for this move.
func (m Move) UCIString() string {
	s := m.FromSquare.String() + m.ToSquare.String()
	if m.PromotionPiece != nil {
		s += m.PromotionPiece.String()
	}
	return s
}
