package domain

// DrawValidator handles draw claim eligibility checks.
type DrawValidator struct{}

// IsThreefoldEligible returns true if the current position has occurred at least 3 times
// in the position history.
func IsThreefoldEligible(positionHistory []string, currentPosition string) bool {
	count := 0
	for _, p := range positionHistory {
		if p == currentPosition {
			count++
		}
	}
	// The current position (just occurred) should already be in history if tracked correctly.
	// We count occurrences in history; if current matches 2 existing entries, this is the 3rd.
	return count >= 3
}

// IsFiftyMoveEligible returns true if the half-move clock has reached 100 (50 full moves).
func IsFiftyMoveEligible(halfMoveClock int) bool {
	return halfMoveClock >= 100
}
