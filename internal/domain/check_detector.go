package domain

// isSquareAttackedBy returns true if the given square is attacked by any piece of the given color.
func isSquareAttackedBy(b BoardState, sq Square, byColor Color) bool {
	// Check attacks from each piece type
	return isPawnAttacking(b, sq, byColor) ||
		isKnightAttacking(b, sq, byColor) ||
		isBishopOrQueenAttacking(b, sq, byColor) ||
		isRookOrQueenAttacking(b, sq, byColor) ||
		isKingAttacking(b, sq, byColor)
}

func isPawnAttacking(b BoardState, sq Square, byColor Color) bool {
	// Pawns attack diagonally; the direction depends on color
	// A pawn of byColor attacks sq if there is a pawn of byColor on the square that
	// would capture onto sq
	var fromRank int
	if byColor == White {
		fromRank = sq.Rank - 1 // white pawns move up (rank increases)
	} else {
		fromRank = sq.Rank + 1 // black pawns move down (rank decreases)
	}
	if fromRank < 0 || fromRank > 7 {
		return false
	}
	for _, df := range []int{-1, 1} {
		fromFile := sq.File + df
		if fromFile < 0 || fromFile > 7 {
			continue
		}
		p := b.Squares[fromRank][fromFile]
		if p.Color == byColor && p.Type == Pawn {
			return true
		}
	}
	return false
}

func isKnightAttacking(b BoardState, sq Square, byColor Color) bool {
	offsets := [][2]int{{2, 1}, {2, -1}, {-2, 1}, {-2, -1}, {1, 2}, {1, -2}, {-1, 2}, {-1, -2}}
	for _, off := range offsets {
		fromFile := sq.File + off[0]
		fromRank := sq.Rank + off[1]
		if fromFile < 0 || fromFile > 7 || fromRank < 0 || fromRank > 7 {
			continue
		}
		p := b.Squares[fromRank][fromFile]
		if p.Color == byColor && p.Type == Knight {
			return true
		}
	}
	return false
}

func isBishopOrQueenAttacking(b BoardState, sq Square, byColor Color) bool {
	dirs := [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}}
	for _, d := range dirs {
		for dist := 1; dist <= 7; dist++ {
			f := sq.File + d[0]*dist
			r := sq.Rank + d[1]*dist
			if f < 0 || f > 7 || r < 0 || r > 7 {
				break
			}
			p := b.Squares[r][f]
			if p.IsEmpty() {
				continue
			}
			if p.Color == byColor && (p.Type == Bishop || p.Type == Queen) {
				return true
			}
			break // blocked by a piece
		}
	}
	return false
}

func isRookOrQueenAttacking(b BoardState, sq Square, byColor Color) bool {
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}
	for _, d := range dirs {
		for dist := 1; dist <= 7; dist++ {
			f := sq.File + d[0]*dist
			r := sq.Rank + d[1]*dist
			if f < 0 || f > 7 || r < 0 || r > 7 {
				break
			}
			p := b.Squares[r][f]
			if p.IsEmpty() {
				continue
			}
			if p.Color == byColor && (p.Type == Rook || p.Type == Queen) {
				return true
			}
			break
		}
	}
	return false
}

func isKingAttacking(b BoardState, sq Square, byColor Color) bool {
	for df := -1; df <= 1; df++ {
		for dr := -1; dr <= 1; dr++ {
			if df == 0 && dr == 0 {
				continue
			}
			f := sq.File + df
			r := sq.Rank + dr
			if f < 0 || f > 7 || r < 0 || r > 7 {
				continue
			}
			p := b.Squares[r][f]
			if p.Color == byColor && p.Type == King {
				return true
			}
		}
	}
	return false
}

// IsInCheck returns true if the given color's king is currently in check.
func IsInCheck(b BoardState, color Color) bool {
	kingSq, found := b.FindKing(color)
	if !found {
		return false
	}
	return isSquareAttackedBy(b, kingSq, color.Opposite())
}
