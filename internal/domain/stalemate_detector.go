package domain

// IsStalemate returns true if the given color is in stalemate.
// Stalemate requires: king is NOT in check AND no legal moves available.
func IsStalemate(b BoardState, color Color) bool {
	return !IsInCheck(b, color) && len(GetLegalMoves(b, color)) == 0
}
