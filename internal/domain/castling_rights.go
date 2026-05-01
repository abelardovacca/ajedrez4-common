package domain

// updateCastlingRights returns updated castling rights after a move.
// Rights are revoked when a king or rook moves, or when a rook is captured.
func updateCastlingRights(b BoardState, from, to Square) BoardState {
	// If king moves, remove all castling rights for that color
	piece := b.GetPiece(from)
	if piece.Type == King {
		if piece.Color == White {
			b.WhiteCastleKing = false
			b.WhiteCastleQueen = false
		} else {
			b.BlackCastleKing = false
			b.BlackCastleQueen = false
		}
	}

	// If a rook moves from its starting square, remove that side's right
	if piece.Type == Rook {
		switch from {
		case (Square{File: 7, Rank: 0}):
			b.WhiteCastleKing = false
		case (Square{File: 0, Rank: 0}):
			b.WhiteCastleQueen = false
		case (Square{File: 7, Rank: 7}):
			b.BlackCastleKing = false
		case (Square{File: 0, Rank: 7}):
			b.BlackCastleQueen = false
		}
	}

	// If a rook is captured on its starting square, remove that castling right
	captured := b.GetPiece(to)
	if captured.Type == Rook {
		switch to {
		case (Square{File: 7, Rank: 0}):
			b.WhiteCastleKing = false
		case (Square{File: 0, Rank: 0}):
			b.WhiteCastleQueen = false
		case (Square{File: 7, Rank: 7}):
			b.BlackCastleKing = false
		case (Square{File: 0, Rank: 7}):
			b.BlackCastleQueen = false
		}
	}

	return b
}
