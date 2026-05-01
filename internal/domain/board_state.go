package domain

// BoardState is an immutable snapshot of all board information needed for
// FEN round-trip and complete rule validation.
// Squares[rank][file]: rank 0 = rank 1, rank 7 = rank 8.
type BoardState struct {
	Squares          [8][8]Piece
	WhiteCastleKing  bool    // White may castle king-side
	WhiteCastleQueen bool    // White may castle queen-side
	BlackCastleKing  bool    // Black may castle king-side
	BlackCastleQueen bool    // Black may castle queen-side
	EnPassantTarget  *Square // Non-nil only if an en passant capture is currently legal
	HalfMoveClock    int     // Moves since last pawn move or capture (50-move rule counter)
	FullMoveNumber   int     // Increments after Black moves
	ActiveColor      Color   // Side to move
}

// GetPiece returns the piece at the given square.
func (b BoardState) GetPiece(sq Square) Piece {
	return b.Squares[sq.Rank][sq.File]
}

// SetPiece returns a new BoardState with the given piece placed at sq.
func (b BoardState) SetPiece(sq Square, p Piece) BoardState {
	b.Squares[sq.Rank][sq.File] = p
	return b
}

// ClearSquare returns a new BoardState with sq cleared.
func (b BoardState) ClearSquare(sq Square) BoardState {
	b.Squares[sq.Rank][sq.File] = Piece{}
	return b
}

// FindKing returns the square of the king of the given color.
// Returns the zero Square and false if no king is found.
func (b BoardState) FindKing(color Color) (Square, bool) {
	for rank := 0; rank < 8; rank++ {
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.Type == King && p.Color == color {
				return Square{File: file, Rank: rank}, true
			}
		}
	}
	return Square{}, false
}

// PieceCount returns the number of pieces of the given type and color.
func (b BoardState) PieceCount(color Color, pieceType PieceType) int {
	count := 0
	for rank := 0; rank < 8; rank++ {
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.Color == color && p.Type == pieceType {
				count++
			}
		}
	}
	return count
}

// AllPieces returns all pieces of a given color with their squares.
func (b BoardState) AllPieces(color Color) []PieceOnSquare {
	var pieces []PieceOnSquare
	for rank := 0; rank < 8; rank++ {
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.Color == color {
				pieces = append(pieces, PieceOnSquare{Piece: p, Square: Square{File: file, Rank: rank}})
			}
		}
	}
	return pieces
}

// PieceOnSquare is a helper pairing a piece with its location.
type PieceOnSquare struct {
	Piece  Piece
	Square Square
}

// StandardStartingPosition returns the BoardState for the standard chess starting position.
func StandardStartingPosition() BoardState {
	var b BoardState
	b.ActiveColor = White
	b.WhiteCastleKing = true
	b.WhiteCastleQueen = true
	b.BlackCastleKing = true
	b.BlackCastleQueen = true
	b.FullMoveNumber = 1

	// White pieces on rank 1 (index 0)
	backRank := [8]PieceType{Rook, Knight, Bishop, Queen, King, Bishop, Knight, Rook}
	for file, pt := range backRank {
		b.Squares[0][file] = Piece{Color: White, Type: pt}
		b.Squares[7][file] = Piece{Color: Black, Type: pt}
	}
	// Pawns on rank 2 (index 1) and rank 7 (index 6)
	for file := 0; file < 8; file++ {
		b.Squares[1][file] = Piece{Color: White, Type: Pawn}
		b.Squares[6][file] = Piece{Color: Black, Type: Pawn}
	}
	return b
}
