package domain

// Color represents the side of a chess player.
type Color int

const (
	NoColor Color = iota
	White
	Black
)

// Opposite returns the opposing color.
func (c Color) Opposite() Color {
	switch c {
	case White:
		return Black
	case Black:
		return White
	default:
		return NoColor
	}
}

// String returns a human-readable name for the color.
func (c Color) String() string {
	switch c {
	case White:
		return "white"
	case Black:
		return "black"
	default:
		return "none"
	}
}
