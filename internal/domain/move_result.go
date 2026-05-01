package domain

// MoveStatus represents the outcome of a submitted move.
type MoveStatus string

const (
	MoveAccepted            MoveStatus = "accepted"
	MoveIllegal             MoveStatus = "illegal"
	MoveGameAlreadyFinished MoveStatus = "game_finished"
	MoveInvalidNotation     MoveStatus = "invalid_notation"
	MoveOutOfTurn           MoveStatus = "out_of_turn"
)

// MoveRejection explains why a move was not accepted.
type MoveRejection struct {
	Code    string // Machine-readable error code
	Message string // Human-readable explanation
	Detail  string // Optional additional context
}

// DrawDecision represents the outcome of a draw claim.
type DrawDecision struct {
	ClaimType  DrawClaimType
	IsEligible bool   // true if draw claim was valid
	Reason     string // "eligible", "not_yet_threefold", "not_yet_fifty", etc.
}

// MoveResult is the complete output of a move submission attempt.
type MoveResult struct {
	Status          MoveStatus
	IsAccepted      bool
	NewGameState    *Game          // Non-nil iff IsAccepted
	RejectionReason *MoveRejection // Non-nil iff not accepted
	DrawDecision    *DrawDecision  // Non-nil iff draw claim was processed
}

func acceptedResult(g *Game) *MoveResult {
	return &MoveResult{
		Status:       MoveAccepted,
		IsAccepted:   true,
		NewGameState: g,
	}
}

func rejectedResult(code, message string) *MoveResult {
	return &MoveResult{
		Status:     MoveIllegal,
		IsAccepted: false,
		RejectionReason: &MoveRejection{
			Code:    code,
			Message: message,
		},
	}
}

func gameFinishedResult() *MoveResult {
	return &MoveResult{
		Status:     MoveGameAlreadyFinished,
		IsAccepted: false,
		RejectionReason: &MoveRejection{
			Code:    "game_finished",
			Message: "The game has already ended",
		},
	}
}

func invalidNotationResult(detail string) *MoveResult {
	return &MoveResult{
		Status:     MoveInvalidNotation,
		IsAccepted: false,
		RejectionReason: &MoveRejection{
			Code:    "invalid_notation",
			Message: "Move notation is malformed",
			Detail:  detail,
		},
	}
}

func outOfTurnResult() *MoveResult {
	return &MoveResult{
		Status:     MoveOutOfTurn,
		IsAccepted: false,
		RejectionReason: &MoveRejection{
			Code:    "out_of_turn",
			Message: "It is not this player's turn",
		},
	}
}
