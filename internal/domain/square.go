package domain

import "fmt"

// Square represents a position on the chess board.
// File: 0=a, 1=b, ..., 7=h
// Rank: 0=rank1, 1=rank2, ..., 7=rank8
type Square struct {
	File int
	Rank int
}

// IsValid returns true if the square is within board bounds.
func (s Square) IsValid() bool {
	return s.File >= 0 && s.File <= 7 && s.Rank >= 0 && s.Rank <= 7
}

// String returns the algebraic notation for the square (e.g., "e2").
func (s Square) String() string {
	if !s.IsValid() {
		return "-"
	}
	return fmt.Sprintf("%c%d", 'a'+rune(s.File), s.Rank+1)
}

// SquareFromString parses an algebraic notation square (e.g., "e2").
// Returns the square and true on success, or zero value and false on failure.
func SquareFromString(s string) (Square, bool) {
	if len(s) != 2 {
		return Square{}, false
	}
	file := int(s[0] - 'a')
	rank := int(s[1] - '1')
	sq := Square{File: file, Rank: rank}
	if !sq.IsValid() {
		return Square{}, false
	}
	return sq, true
}
