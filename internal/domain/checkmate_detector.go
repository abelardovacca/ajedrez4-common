package domain

// IsCheckmate returns true if the given color is in checkmate.
// Checkmate requires: king is in check AND no legal moves available.
func IsCheckmate(b BoardState, color Color) bool {
	return IsInCheck(b, color) && len(GetLegalMoves(b, color)) == 0
}
