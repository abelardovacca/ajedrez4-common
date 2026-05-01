package domain

// PieceType represents the type of a chess piece.
type PieceType int

const (
	NoPieceType PieceType = iota
	King
	Queen
	Rook
	Bishop
	Knight
	Pawn
)

// String returns the UCI/FEN character for this piece type (lowercase).
func (pt PieceType) String() string {
	switch pt {
	case King:
		return "k"
	case Queen:
		return "q"
	case Rook:
		return "r"
	case Bishop:
		return "b"
	case Knight:
		return "n"
	case Pawn:
		return "p"
	default:
		return ""
	}
}

// pieceTypeFromRune converts a FEN character to a PieceType.
// Accepts both uppercase and lowercase.
func PieceTypeFromRune(r rune) (PieceType, bool) {
	switch r {
	case 'k', 'K':
		return King, true
	case 'q', 'Q':
		return Queen, true
	case 'r', 'R':
		return Rook, true
	case 'b', 'B':
		return Bishop, true
	case 'n', 'N':
		return Knight, true
	case 'p', 'P':
		return Pawn, true
	default:
		return NoPieceType, false
	}
}

// promotionPieceFromRune converts a UCI promotion character to a PieceType.
// Only q, r, b, n are valid promotion targets.
func PromotionPieceFromRune(r rune) (PieceType, bool) {
	switch r {
	case 'q', 'Q':
		return Queen, true
	case 'r', 'R':
		return Rook, true
	case 'b', 'B':
		return Bishop, true
	case 'n', 'N':
		return Knight, true
	default:
		return NoPieceType, false
	}
}
