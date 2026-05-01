package domain

// IsInsufficientMaterial returns true if the position is a draw by insufficient material.
// Covers: K vs K, K+B vs K, K+N vs K, K+B vs K+B (same-colored bishops).
func IsInsufficientMaterial(b BoardState) bool {
	var whitePieces, blackPieces []PieceOnSquare
	for rank := 0; rank < 8; rank++ {
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.IsEmpty() {
				continue
			}
			if p.Color == White {
				whitePieces = append(whitePieces, PieceOnSquare{Piece: p, Square: Square{File: file, Rank: rank}})
			} else {
				blackPieces = append(blackPieces, PieceOnSquare{Piece: p, Square: Square{File: file, Rank: rank}})
			}
		}
	}

	// K vs K
	if len(whitePieces) == 1 && len(blackPieces) == 1 {
		return true
	}

	// K+B vs K or K+N vs K (either side)
	if len(whitePieces) == 2 && len(blackPieces) == 1 {
		return isSingleMinorPiece(whitePieces)
	}
	if len(whitePieces) == 1 && len(blackPieces) == 2 {
		return isSingleMinorPiece(blackPieces)
	}

	// K+B vs K+B (same-colored bishops)
	if len(whitePieces) == 2 && len(blackPieces) == 2 {
		wb := bishopSquare(whitePieces)
		bb := bishopSquare(blackPieces)
		if wb != nil && bb != nil {
			return squareColor(*wb) == squareColor(*bb)
		}
	}

	return false
}

// isSingleMinorPiece returns true if the piece list contains only K+B or K+N.
func isSingleMinorPiece(pieces []PieceOnSquare) bool {
	if len(pieces) != 2 {
		return false
	}
	for _, pos := range pieces {
		if pos.Piece.Type == Bishop || pos.Piece.Type == Knight {
			return true
		}
	}
	return false
}

// bishopSquare returns the square of the bishop in a list of 2 pieces (K+B), or nil.
func bishopSquare(pieces []PieceOnSquare) *Square {
	for _, pos := range pieces {
		if pos.Piece.Type == Bishop {
			sq := pos.Square
			return &sq
		}
	}
	return nil
}

// squareColor returns 0 for light squares, 1 for dark squares.
func squareColor(sq Square) int {
	return (sq.File + sq.Rank) % 2
}
