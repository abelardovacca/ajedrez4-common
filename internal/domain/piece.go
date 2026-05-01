package domain

// Piece represents a chess piece on the board.
// An empty square is represented as Piece{Color: NoColor, Type: NoPieceType}.
type Piece struct {
	Color Color
	Type  PieceType
}

// IsEmpty returns true if this represents an empty square.
func (p Piece) IsEmpty() bool {
	return p.Type == NoPieceType
}

// FENChar returns the FEN character for this piece.
// White pieces are uppercase, black pieces are lowercase.
func (p Piece) FENChar() rune {
	if p.IsEmpty() {
		return '.'
	}
	ch := rune(p.Type.String()[0])
	if p.Color == White {
		ch -= 32 // to uppercase
	}
	return ch
}
