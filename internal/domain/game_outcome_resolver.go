package domain

// DetermineOutcome evaluates board state after a move and returns the resulting game status.
// Returns InProgress if the game continues, or the terminal status.
func DetermineOutcome(b BoardState, nextColor Color, positionHistory []string, currentPosition string) GameStatus {
	// Insufficient material (automatic draw)
	if IsInsufficientMaterial(b) {
		return DrawInsufficientMaterial
	}

	// Checkmate
	if IsCheckmate(b, nextColor) {
		if nextColor == White {
			return WhiteCheckmate // White was checkmated; Black wins
		}
		return BlackCheckmate // Black was checkmated; White wins
	}

	// Stalemate
	if IsStalemate(b, nextColor) {
		return Stalemate
	}

	// 50-move rule (automatic detection — NOT claim-based; library auto-detects here
	// but callers must explicitly claim via ClaimDraw for it to be enforced)
	// Note: per spec, draw detection is claim-based for threefold/50-move.
	// We only return InProgress here; callers must call ClaimDraw explicitly.

	return InProgress
}
