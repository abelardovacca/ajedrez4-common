package domain

// candidateSquares returns all squares a piece on fromSq could potentially move to
// IGNORING check constraints. These are pseudo-legal moves.
func candidateSquares(b BoardState, fromSq Square) []Square {
	p := b.GetPiece(fromSq)
	if p.IsEmpty() {
		return nil
	}
	switch p.Type {
	case Pawn:
		return pawnCandidates(b, fromSq, p.Color)
	case Knight:
		return knightCandidates(b, fromSq, p.Color)
	case Bishop:
		return slidingCandidates(b, fromSq, p.Color, [][2]int{{1, 1}, {1, -1}, {-1, 1}, {-1, -1}})
	case Rook:
		return slidingCandidates(b, fromSq, p.Color, [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}})
	case Queen:
		return slidingCandidates(b, fromSq, p.Color, [][2]int{
			{1, 0}, {-1, 0}, {0, 1}, {0, -1},
			{1, 1}, {1, -1}, {-1, 1}, {-1, -1},
		})
	case King:
		return kingCandidates(b, fromSq, p.Color)
	}
	return nil
}

func slidingCandidates(b BoardState, fromSq Square, color Color, dirs [][2]int) []Square {
	var squares []Square
	for _, d := range dirs {
		for dist := 1; dist <= 7; dist++ {
			f := fromSq.File + d[0]*dist
			r := fromSq.Rank + d[1]*dist
			if f < 0 || f > 7 || r < 0 || r > 7 {
				break
			}
			target := b.Squares[r][f]
			if target.Color == color {
				break // blocked by own piece
			}
			squares = append(squares, Square{File: f, Rank: r})
			if !target.IsEmpty() {
				break // capture: can't go further
			}
		}
	}
	return squares
}

func knightCandidates(b BoardState, fromSq Square, color Color) []Square {
	offsets := [][2]int{{2, 1}, {2, -1}, {-2, 1}, {-2, -1}, {1, 2}, {1, -2}, {-1, 2}, {-1, -2}}
	var squares []Square
	for _, off := range offsets {
		f := fromSq.File + off[0]
		r := fromSq.Rank + off[1]
		if f < 0 || f > 7 || r < 0 || r > 7 {
			continue
		}
		if b.Squares[r][f].Color == color {
			continue
		}
		squares = append(squares, Square{File: f, Rank: r})
	}
	return squares
}

func kingCandidates(b BoardState, fromSq Square, color Color) []Square {
	var squares []Square
	for df := -1; df <= 1; df++ {
		for dr := -1; dr <= 1; dr++ {
			if df == 0 && dr == 0 {
				continue
			}
			f := fromSq.File + df
			r := fromSq.Rank + dr
			if f < 0 || f > 7 || r < 0 || r > 7 {
				continue
			}
			if b.Squares[r][f].Color == color {
				continue
			}
			squares = append(squares, Square{File: f, Rank: r})
		}
	}
	return squares
}

func pawnCandidates(b BoardState, fromSq Square, color Color) []Square {
	var squares []Square
	var dir, startRank, promoRank int
	if color == White {
		dir = 1
		startRank = 1
		promoRank = 7
	} else {
		dir = -1
		startRank = 6
		promoRank = 0
	}
	_ = promoRank // promotion is handled elsewhere (just includes target square)

	// Forward 1
	r1 := fromSq.Rank + dir
	if r1 >= 0 && r1 <= 7 && b.Squares[r1][fromSq.File].IsEmpty() {
		squares = append(squares, Square{File: fromSq.File, Rank: r1})
		// Forward 2 from starting rank
		if fromSq.Rank == startRank {
			r2 := fromSq.Rank + 2*dir
			if b.Squares[r2][fromSq.File].IsEmpty() {
				squares = append(squares, Square{File: fromSq.File, Rank: r2})
			}
		}
	}

	// Diagonal captures
	for _, df := range []int{-1, 1} {
		cf := fromSq.File + df
		if cf < 0 || cf > 7 {
			continue
		}
		cr := fromSq.Rank + dir
		if cr < 0 || cr > 7 {
			continue
		}
		target := b.Squares[cr][cf]
		if !target.IsEmpty() && target.Color != color {
			squares = append(squares, Square{File: cf, Rank: cr})
		}
		// En passant
		if b.EnPassantTarget != nil && b.EnPassantTarget.File == cf && b.EnPassantTarget.Rank == cr {
			squares = append(squares, Square{File: cf, Rank: cr})
		}
	}
	return squares
}
