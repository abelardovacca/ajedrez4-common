package domain

// GameStatus represents the lifecycle state of a chess game.
type GameStatus string

const (
	InProgress               GameStatus = "in_progress"
	WhiteCheckmate           GameStatus = "white_checkmate"            // White was checkmated; Black wins
	BlackCheckmate           GameStatus = "black_checkmate"            // Black was checkmated; White wins
	Stalemate                GameStatus = "stalemate"                  // Draw by stalemate
	DrawThreefold            GameStatus = "draw_threefold"             // Draw by threefold repetition
	DrawFiftyMove            GameStatus = "draw_fifty_move"            // Draw by 50-move rule
	DrawInsufficientMaterial GameStatus = "draw_insufficient_material" // Draw by insufficient material
	DrawResignation          GameStatus = "draw_resignation"           // Not a draw — player resigned; opponent wins
	WhiteResigned            GameStatus = "white_resigned"             // White resigned; Black wins
	BlackResigned            GameStatus = "black_resigned"             // Black resigned; White wins
)

// IsTerminal returns true if the game is finished.
func (s GameStatus) IsTerminal() bool {
	return s != InProgress
}
