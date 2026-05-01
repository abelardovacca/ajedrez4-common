package domain

// GameResult represents the final result category of a game.
type GameResult int

const (
	ResultInProgress GameResult = iota
	ResultWhiteWins
	ResultBlackWins
	ResultDraw
)

// GameOutcome contains the finalized result when a game is over.
type GameOutcome struct {
	Result     GameResult
	Winner     Color  // NoColor for draws
	DrawReason string // "threefold", "fifty_move", "insufficient_material", "stalemate"
}
