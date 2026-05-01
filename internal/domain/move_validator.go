package domain

// applyMove applies a validated Move to a BoardState, returning the new state.
// This function does not validate legality — call IsLegalMove first.
func applyMove(b BoardState, m Move) BoardState {
	piece := b.GetPiece(m.FromSquare)
	to := m.ToSquare
	from := m.FromSquare
	color := piece.Color

	// Detect castling: king moves 2 squares
	if piece.Type == King && abs(to.File-from.File) == 2 {
		b = applyCastling(b, m)
	} else {
		// Update castling rights before moving
		b = updateCastlingRights(b, from, to)

		// En passant capture: pawn moves diagonally to empty square
		isEnPassant := piece.Type == Pawn && from.File != to.File && b.GetPiece(to).IsEmpty()
		if isEnPassant {
			capturedPawnRank := from.Rank // the captured pawn is on the same rank as the capturing pawn
			b = b.ClearSquare(Square{File: to.File, Rank: capturedPawnRank})
		}

		// Place piece on destination
		placedPiece := piece
		if m.PromotionPiece != nil {
			placedPiece = Piece{Color: color, Type: *m.PromotionPiece}
		}
		b = b.SetPiece(to, placedPiece)
		b = b.ClearSquare(from)
	}

	// Update en passant target
	b.EnPassantTarget = enPassantTarget(from, to, piece)

	// Half-move clock is handled in applyMoveWithClocks, not here.
	// Switch active color
	b.ActiveColor = color.Opposite()

	return b
}

// applyMoveWithClocks applies a move and correctly updates half-move clock and full-move number.
func applyMoveWithClocks(b BoardState, m Move) BoardState {
	piece := b.GetPiece(m.FromSquare)
	capturedPiece := b.GetPiece(m.ToSquare)

	// En passant: pawn moves diagonally to empty square — still a capture
	isEnPassantCapture := piece.Type == Pawn &&
		m.FromSquare.File != m.ToSquare.File &&
		capturedPiece.IsEmpty()

	isPawnMove := piece.Type == Pawn
	isCapture := !capturedPiece.IsEmpty() || isEnPassantCapture

	b = applyMove(b, m)

	// Update half-move clock (reset on pawn move or capture)
	if isPawnMove || isCapture {
		b.HalfMoveClock = 0
	} else {
		b.HalfMoveClock++
	}

	// Full-move number increments after Black moves
	if piece.Color == Black {
		b.FullMoveNumber++
	}

	return b
}

// GetLegalMoves returns all legal moves for the given color on board b.
func GetLegalMoves(b BoardState, color Color) []Move {
	var legal []Move

	// Regular moves
	for rank := 0; rank < 8; rank++ {
		for file := 0; file < 8; file++ {
			fromSq := Square{File: file, Rank: rank}
			p := b.GetPiece(fromSq)
			if p.IsEmpty() || p.Color != color {
				continue
			}
			candidates := candidateSquares(b, fromSq)
			for _, toSq := range candidates {
				m := Move{FromSquare: fromSq, ToSquare: toSq}
				// Handle pawn promotion: generate all promotion options
				if p.Type == Pawn && isPromotionRank(toSq, color) {
					for _, pt := range []PieceType{Queen, Rook, Bishop, Knight} {
						pt := pt
						pm := Move{FromSquare: fromSq, ToSquare: toSq, PromotionPiece: &pt}
						if !moveLeavesKingInCheck(b, pm, color) {
							legal = append(legal, pm)
						}
					}
					continue
				}
				if !moveLeavesKingInCheck(b, m, color) {
					legal = append(legal, m)
				}
			}
		}
	}

	// Castling moves
	for _, castleMove := range castlingMoves(b, color) {
		if !moveLeavesKingInCheck(b, castleMove, color) {
			legal = append(legal, castleMove)
		}
	}

	return legal
}

// IsLegalMove checks if a specific move is legal.
func IsLegalMove(b BoardState, m Move, color Color) bool {
	for _, legal := range GetLegalMoves(b, color) {
		if legal.FromSquare == m.FromSquare && legal.ToSquare == m.ToSquare {
			// For promotions, also check the promotion piece matches
			if legal.PromotionPiece == nil && m.PromotionPiece == nil {
				return true
			}
			if legal.PromotionPiece != nil && m.PromotionPiece != nil &&
				*legal.PromotionPiece == *m.PromotionPiece {
				return true
			}
		}
	}
	return false
}

// moveLeavesKingInCheck returns true if applying m leaves color's king in check.
func moveLeavesKingInCheck(b BoardState, m Move, color Color) bool {
	piece := b.GetPiece(m.FromSquare)
	if piece.Type == King && abs(m.ToSquare.File-m.FromSquare.File) == 2 {
		// Castling: validate king doesn't pass through check
		// (already validated in castlingMoves, but double-check)
		after := applyCastling(b, m)
		return IsInCheck(after, color)
	}
	after := applyMove(b, m)
	return IsInCheck(after, color)
}

// isPromotionRank returns true if the pawn reaching toSq requires promotion.
func isPromotionRank(toSq Square, color Color) bool {
	if color == White {
		return toSq.Rank == 7
	}
	return toSq.Rank == 0
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

// ValidateMove validates a UCI notation string and checks legality on the board.
// Returns the parsed Move and rejection code (empty string if valid).
func ValidateMove(b BoardState, notation string, activeColor Color) (Move, string) {
	// Parse notation
	m, errCode := ParseUCIMove(notation)
	if errCode != "" {
		return Move{}, errCode
	}

	fromSq := m.FromSquare
	piece := b.GetPiece(fromSq)

	// Check piece exists
	if piece.IsEmpty() {
		return Move{}, "no_piece_on_square"
	}

	// Check correct color
	if piece.Color != activeColor {
		return Move{}, "wrong_piece_color"
	}

	// Check promotion requirement
	if piece.Type == Pawn && isPromotionRank(m.ToSquare, activeColor) {
		if m.PromotionPiece == nil {
			return Move{}, "missing_promotion"
		}
		if *m.PromotionPiece == King || *m.PromotionPiece == Pawn {
			return Move{}, "invalid_promotion_piece"
		}
	} else if m.PromotionPiece != nil {
		return Move{}, "invalid_notation"
	}

	// Check move legality
	if !IsLegalMove(b, m, activeColor) {
		return Move{}, "illegal_move"
	}

	return m, ""
}
