package domain

// Game is the central aggregate root representing one chess match.
// All fields are private; the struct is immutable after creation.
// Every mutation returns a new *Game instance.
type Game struct {
	id              string
	status          GameStatus
	board           BoardState
	activePlayer    Color
	moveHistory     []string // UCI notation strings
	outcome         *GameOutcome
	positionHistory []string // FEN position keys (for threefold repetition)
}

// --- Accessors ---

// ID returns the game identifier.
func (g *Game) ID() string { return g.id }

// Status returns the current game status.
func (g *Game) Status() GameStatus { return g.status }

// ActivePlayer returns the color that must move next.
func (g *Game) ActivePlayer() Color { return g.activePlayer }

// Board returns the current board state.
func (g *Game) Board() BoardState { return g.board }

// LastMove returns the most recent accepted move in UCI notation, or "" if none.
func (g *Game) LastMove() string {
	if len(g.moveHistory) == 0 {
		return ""
	}
	return g.moveHistory[len(g.moveHistory)-1]
}

// MoveHistory returns all accepted moves in UCI notation.
func (g *Game) MoveHistory() []string {
	result := make([]string, len(g.moveHistory))
	copy(result, g.moveHistory)
	return result
}

// Outcome returns the game outcome, or nil if the game is in progress.
func (g *Game) Outcome() *GameOutcome { return g.outcome }

// PositionHistory returns the internal position history keys (for draw detection).
func (g *Game) PositionHistory() []string {
	result := make([]string, len(g.positionHistory))
	copy(result, g.positionHistory)
	return result
}

// --- Factories ---

// NewGame creates a new chess game in the standard starting position.
func NewGame(gameID string) *Game {
	board := StandardStartingPosition()
	return &Game{
		id:              gameID,
		status:          InProgress,
		board:           board,
		activePlayer:    White,
		positionHistory: []string{positionKey(board)},
	}
}

// NewGameFromFEN creates a new Game from an already-decoded board state.
// This is intended to be called by the FEN adapter after decoding a FEN string.
func NewGameFromFEN(id string, board BoardState) *Game {
	return newGameFromBoard(id, board)
}

// newGameFromBoard creates a new Game from an existing board state.
func newGameFromBoard(id string, board BoardState) *Game {
	return &Game{
		id:              id,
		status:          InProgress,
		board:           board,
		activePlayer:    board.ActiveColor,
		positionHistory: []string{positionKey(board)},
	}
}

// --- Mutations (each returns a new *Game) ---

// SubmitMove processes a move in UCI notation.
// Returns a *MoveResult containing the outcome and (if accepted) the new game state.
func (g *Game) SubmitMove(notation string) *MoveResult {
	if g.status.IsTerminal() {
		return gameFinishedResult()
	}

	// Parse and validate notation
	m, errCode := ParseUCIMove(notation)
	if errCode != "" {
		return invalidNotationResult(notation)
	}

	// Check piece exists
	piece := g.board.GetPiece(m.FromSquare)
	if piece.IsEmpty() {
		return rejectedResult("no_piece_on_square", "No piece on square "+m.FromSquare.String())
	}

	// Check correct color
	if piece.Color != g.activePlayer {
		if piece.Color != NoColor {
			return outOfTurnResult()
		}
		return rejectedResult("no_piece_on_square", "No piece on square "+m.FromSquare.String())
	}

	// Check promotion requirement
	if piece.Type == Pawn && isPromotionRank(m.ToSquare, g.activePlayer) {
		if m.PromotionPiece == nil {
			return rejectedResult("missing_promotion", "Pawn promotion requires a piece choice")
		}
		if *m.PromotionPiece == King || *m.PromotionPiece == Pawn {
			return rejectedResult("invalid_promotion_piece", "Cannot promote to king or pawn")
		}
	} else if m.PromotionPiece != nil {
		return rejectedResult("invalid_notation", "Promotion piece specified for non-promoting move")
	}

	// Check legality
	if !IsLegalMove(g.board, m, g.activePlayer) {
		return rejectedResult("illegal_move", "Move is not legal in this position")
	}

	// Apply the move
	newBoard := applyMoveWithClocks(g.board, m)

	// Build new history
	newHistory := make([]string, len(g.moveHistory)+1)
	copy(newHistory, g.moveHistory)
	newHistory[len(g.moveHistory)] = m.UCIString()

	// Build position history (for threefold detection)
	newPosHistory := make([]string, len(g.positionHistory)+1)
	copy(newPosHistory, g.positionHistory)
	posKey := positionKey(newBoard)
	newPosHistory[len(g.positionHistory)] = posKey

	// Determine next active color
	nextColor := g.activePlayer.Opposite()

	// Determine new game status
	newStatus := DetermineOutcome(newBoard, nextColor, newPosHistory, posKey)

	var newOutcome *GameOutcome
	if newStatus != InProgress {
		newOutcome = buildOutcome(newStatus)
	}

	newGame := &Game{
		id:              g.id,
		status:          newStatus,
		board:           newBoard,
		activePlayer:    nextColor,
		moveHistory:     newHistory,
		outcome:         newOutcome,
		positionHistory: newPosHistory,
	}

	return acceptedResult(newGame)
}

// ClaimDraw attempts to claim a draw by the given type.
func (g *Game) ClaimDraw(claimType DrawClaimType) *MoveResult {
	if g.status.IsTerminal() {
		return gameFinishedResult()
	}

	switch claimType {
	case DrawClaimThreefold:
		posKey := positionKey(g.board)
		if !IsThreefoldEligible(g.positionHistory, posKey) {
			return &MoveResult{
				Status:     MoveIllegal,
				IsAccepted: false,
				RejectionReason: &MoveRejection{
					Code:    "draw_claim_ineligible",
					Message: "Threefold repetition has not occurred",
				},
				DrawDecision: &DrawDecision{
					ClaimType:  claimType,
					IsEligible: false,
					Reason:     "not_yet_threefold",
				},
			}
		}
		newGame := g.withStatus(DrawThreefold, &GameOutcome{Result: ResultDraw, DrawReason: "threefold"})
		return &MoveResult{
			Status:       MoveAccepted,
			IsAccepted:   true,
			NewGameState: newGame,
			DrawDecision: &DrawDecision{ClaimType: claimType, IsEligible: true, Reason: "eligible"},
		}

	case DrawClaimFiftyMove:
		if !IsFiftyMoveEligible(g.board.HalfMoveClock) {
			return &MoveResult{
				Status:     MoveIllegal,
				IsAccepted: false,
				RejectionReason: &MoveRejection{
					Code:    "draw_claim_ineligible",
					Message: "50-move rule threshold not reached",
				},
				DrawDecision: &DrawDecision{
					ClaimType:  claimType,
					IsEligible: false,
					Reason:     "not_yet_fifty",
				},
			}
		}
		newGame := g.withStatus(DrawFiftyMove, &GameOutcome{Result: ResultDraw, DrawReason: "fifty_move"})
		return &MoveResult{
			Status:       MoveAccepted,
			IsAccepted:   true,
			NewGameState: newGame,
			DrawDecision: &DrawDecision{ClaimType: claimType, IsEligible: true, Reason: "eligible"},
		}
	}

	return rejectedResult("invalid_notation", "Unknown draw claim type")
}

// Resign ends the game with the opponent declared as winner.
func (g *Game) Resign(resigningColor Color) *MoveResult {
	if g.status.IsTerminal() {
		return gameFinishedResult()
	}

	var newStatus GameStatus
	winner := resigningColor.Opposite()
	if resigningColor == White {
		newStatus = WhiteResigned
	} else {
		newStatus = BlackResigned
	}

	newGame := g.withStatus(newStatus, &GameOutcome{
		Result: func() GameResult {
			if winner == White {
				return ResultWhiteWins
			}
			return ResultBlackWins
		}(),
		Winner: winner,
	})
	return acceptedResult(newGame)
}

// withStatus returns a copy of the game with the given status and outcome.
func (g *Game) withStatus(status GameStatus, outcome *GameOutcome) *Game {
	newG := *g // shallow copy
	newG.status = status
	newG.outcome = outcome
	return &newG
}

// --- Helpers ---

// positionKey returns a string key for the current position suitable for
// threefold repetition detection. Includes piece placement, active color,
// castling rights, and en passant target — but NOT move clocks.
func positionKey(b BoardState) string {
	key := make([]byte, 0, 80)
	for rank := 7; rank >= 0; rank-- {
		empty := 0
		for file := 0; file < 8; file++ {
			p := b.Squares[rank][file]
			if p.IsEmpty() {
				empty++
			} else {
				if empty > 0 {
					key = append(key, byte('0'+empty))
					empty = 0
				}
				key = append(key, byte(p.FENChar()))
			}
		}
		if empty > 0 {
			key = append(key, byte('0'+empty))
		}
		if rank > 0 {
			key = append(key, '/')
		}
	}
	key = append(key, ' ')
	if b.ActiveColor == White {
		key = append(key, 'w')
	} else {
		key = append(key, 'b')
	}
	key = append(key, ' ')

	// Castling rights
	castle := ""
	if b.WhiteCastleKing {
		castle += "K"
	}
	if b.WhiteCastleQueen {
		castle += "Q"
	}
	if b.BlackCastleKing {
		castle += "k"
	}
	if b.BlackCastleQueen {
		castle += "q"
	}
	if castle == "" {
		castle = "-"
	}
	key = append(key, []byte(castle)...)
	key = append(key, ' ')

	// En passant target
	if b.EnPassantTarget != nil {
		key = append(key, []byte(b.EnPassantTarget.String())...)
	} else {
		key = append(key, '-')
	}

	return string(key)
}

// buildOutcome creates a GameOutcome from a terminal GameStatus.
func buildOutcome(status GameStatus) *GameOutcome {
	switch status {
	case WhiteCheckmate:
		return &GameOutcome{Result: ResultBlackWins, Winner: Black}
	case BlackCheckmate:
		return &GameOutcome{Result: ResultWhiteWins, Winner: White}
	case Stalemate:
		return &GameOutcome{Result: ResultDraw, DrawReason: "stalemate"}
	case DrawInsufficientMaterial:
		return &GameOutcome{Result: ResultDraw, DrawReason: "insufficient_material"}
	case DrawThreefold:
		return &GameOutcome{Result: ResultDraw, DrawReason: "threefold"}
	case DrawFiftyMove:
		return &GameOutcome{Result: ResultDraw, DrawReason: "fifty_move"}
	case WhiteResigned:
		return &GameOutcome{Result: ResultBlackWins, Winner: Black}
	case BlackResigned:
		return &GameOutcome{Result: ResultWhiteWins, Winner: White}
	}
	return nil
}
