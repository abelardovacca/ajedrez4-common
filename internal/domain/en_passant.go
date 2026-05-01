package domain

// enPassantTarget returns the en passant target square after a pawn double-push.
// Returns nil if the last move was not a pawn double-push.
func enPassantTarget(fromSq, toSq Square, movingPiece Piece) *Square {
	if movingPiece.Type != Pawn {
		return nil
	}
	rankDiff := toSq.Rank - fromSq.Rank
	if rankDiff != 2 && rankDiff != -2 {
		return nil
	}
	// The en passant target square is the one skipped over
	var targetRank int
	if rankDiff == 2 {
		targetRank = fromSq.Rank + 1
	} else {
		targetRank = fromSq.Rank - 1
	}
	sq := Square{File: fromSq.File, Rank: targetRank}
	return &sq
}
