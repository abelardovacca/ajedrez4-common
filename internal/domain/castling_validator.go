package domain

// castlingMoves returns any castling moves available for the active player's king.
// The move is represented as king's from/to squares.
func castlingMoves(b BoardState, color Color) []Move {
	var moves []Move

	var kingRank int
	var hasCastleKing, hasCastleQueen bool
	if color == White {
		kingRank = 0
		hasCastleKing = b.WhiteCastleKing
		hasCastleQueen = b.WhiteCastleQueen
	} else {
		kingRank = 7
		hasCastleKing = b.BlackCastleKing
		hasCastleQueen = b.BlackCastleQueen
	}

	kingSq := Square{File: 4, Rank: kingRank}
	if b.GetPiece(kingSq).Type != King || b.GetPiece(kingSq).Color != color {
		return nil // King not on expected square
	}
	if IsInCheck(b, color) {
		return nil // Can't castle out of check
	}

	// King-side castling (files 5 and 6 must be empty, not attacked)
	if hasCastleKing {
		if b.Squares[kingRank][5].IsEmpty() && b.Squares[kingRank][6].IsEmpty() {
			rookSq := Square{File: 7, Rank: kingRank}
			if b.GetPiece(rookSq).Type == Rook && b.GetPiece(rookSq).Color == color {
				// King may not pass through or land on attacked square
				passThrough := Square{File: 5, Rank: kingRank}
				dest := Square{File: 6, Rank: kingRank}
				if !isSquareAttackedBy(b, passThrough, color.Opposite()) &&
					!isSquareAttackedBy(b, dest, color.Opposite()) {
					moves = append(moves, Move{FromSquare: kingSq, ToSquare: dest})
				}
			}
		}
	}

	// Queen-side castling (files 1, 2, 3 must be empty; king passes through 3 and 2)
	if hasCastleQueen {
		if b.Squares[kingRank][1].IsEmpty() && b.Squares[kingRank][2].IsEmpty() && b.Squares[kingRank][3].IsEmpty() {
			rookSq := Square{File: 0, Rank: kingRank}
			if b.GetPiece(rookSq).Type == Rook && b.GetPiece(rookSq).Color == color {
				passThrough := Square{File: 3, Rank: kingRank}
				dest := Square{File: 2, Rank: kingRank}
				if !isSquareAttackedBy(b, passThrough, color.Opposite()) &&
					!isSquareAttackedBy(b, dest, color.Opposite()) {
					moves = append(moves, Move{FromSquare: kingSq, ToSquare: dest})
				}
			}
		}
	}

	return moves
}

// applyCastling applies a castling move (king move) and also moves the rook.
// Returns the updated board.
func applyCastling(b BoardState, m Move) BoardState {
	color := b.GetPiece(m.FromSquare).Color
	rank := m.FromSquare.Rank

	// Move king
	b = b.SetPiece(m.ToSquare, b.GetPiece(m.FromSquare))
	b = b.ClearSquare(m.FromSquare)

	// Move rook
	if m.ToSquare.File == 6 { // King-side
		rookFrom := Square{File: 7, Rank: rank}
		rookTo := Square{File: 5, Rank: rank}
		b = b.SetPiece(rookTo, b.GetPiece(rookFrom))
		b = b.ClearSquare(rookFrom)
	} else { // Queen-side (file 2)
		rookFrom := Square{File: 0, Rank: rank}
		rookTo := Square{File: 3, Rank: rank}
		b = b.SetPiece(rookTo, b.GetPiece(rookFrom))
		b = b.ClearSquare(rookFrom)
	}

	// Remove castling rights for this color
	if color == White {
		b.WhiteCastleKing = false
		b.WhiteCastleQueen = false
	} else {
		b.BlackCastleKing = false
		b.BlackCastleQueen = false
	}

	return b
}
