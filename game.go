// Package chess provides a programmatic chess library for playing and managing chess games.
//
// Create a game with NewGame or restore from FEN with NewGameFromFEN.
// Submit moves using UCI coordinate notation ("e2e4", "e7e8q", etc.).
// The library uses immutable state transitions — every operation returns a new Game.
//
// Example:
//
//	game := chess.NewGame("match-1")
//	result := game.SubmitMove("e2e4")
//	if result.IsAccepted {
//	    game = result.NewGameState
//	}
package chess

import (
	"github.com/ajedrez4/ajedrez4-common/internal/adapters/errors"
	"github.com/ajedrez4/ajedrez4-common/internal/adapters/fen"
	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// --- Public type aliases exposing domain types ---

// Color represents the side of a player.
type Color = domain.Color

const (
	NoColor = domain.NoColor
	White   = domain.White
	Black   = domain.Black
)

// PieceType represents the kind of chess piece.
type PieceType = domain.PieceType

const (
	NoPieceType = domain.NoPieceType
	King        = domain.King
	Queen       = domain.Queen
	Rook        = domain.Rook
	Bishop      = domain.Bishop
	Knight      = domain.Knight
	Pawn        = domain.Pawn
)

// Square is a position on the board (File 0-7 = a-h, Rank 0-7 = 1-8).
type Square = domain.Square

// Piece is a chess piece on the board.
type Piece = domain.Piece

// BoardState is an immutable snapshot of all board information.
type BoardState = domain.BoardState

// GameStatus is the lifecycle state of a game.
type GameStatus = domain.GameStatus

const (
	InProgress               = domain.InProgress
	WhiteCheckmate           = domain.WhiteCheckmate
	BlackCheckmate           = domain.BlackCheckmate
	Stalemate                = domain.Stalemate
	DrawThreefold            = domain.DrawThreefold
	DrawFiftyMove            = domain.DrawFiftyMove
	DrawInsufficientMaterial = domain.DrawInsufficientMaterial
	WhiteResigned            = domain.WhiteResigned
	BlackResigned            = domain.BlackResigned
)

// GameResult is the final result category.
type GameResult = domain.GameResult

const (
	ResultInProgress = domain.ResultInProgress
	ResultWhiteWins  = domain.ResultWhiteWins
	ResultBlackWins  = domain.ResultBlackWins
	ResultDraw       = domain.ResultDraw
)

// GameOutcome contains the finalized game result.
type GameOutcome = domain.GameOutcome

// DrawClaimType identifies which draw condition is being claimed.
type DrawClaimType = domain.DrawClaimType

const (
	DrawClaimThreefold = domain.DrawClaimThreefold
	DrawClaimFiftyMove = domain.DrawClaimFiftyMove
)

// MoveStatus is the outcome status of a submitted move.
type MoveStatus = domain.MoveStatus

const (
	MoveAccepted            = domain.MoveAccepted
	MoveIllegal             = domain.MoveIllegal
	MoveGameAlreadyFinished = domain.MoveGameAlreadyFinished
	MoveInvalidNotation     = domain.MoveInvalidNotation
	MoveOutOfTurn           = domain.MoveOutOfTurn
)

// MoveRejection explains why a move was rejected.
type MoveRejection = domain.MoveRejection

// DrawDecision is the result of a draw claim.
type DrawDecision = domain.DrawDecision

// FENError is returned when a FEN string is invalid.
type FENError = errors.FENError

// --- Game type ---

// Game is the public chess game aggregate root.
// It is a thin wrapper around the internal domain.Game that adds FEN export/import.
// All operations are immutable — methods return new *Game instances.
type Game struct {
	inner *domain.Game
}

// --- Accessors ---

// ID returns the game identifier.
func (g *Game) ID() string { return g.inner.ID() }

// Status returns the current game status.
func (g *Game) Status() GameStatus { return g.inner.Status() }

// ActivePlayer returns the color that must move next.
func (g *Game) ActivePlayer() Color { return g.inner.ActivePlayer() }

// Board returns the current board state.
func (g *Game) Board() BoardState { return g.inner.Board() }

// LastMove returns the most recent accepted move in UCI notation, or "".
func (g *Game) LastMove() string { return g.inner.LastMove() }

// MoveHistory returns all accepted moves in UCI notation.
func (g *Game) MoveHistory() []string { return g.inner.MoveHistory() }

// Outcome returns the game outcome, or nil if the game is still in progress.
func (g *Game) Outcome() *GameOutcome { return g.inner.Outcome() }

// ExportFEN returns the current position as a FEN string.
// The output is deterministic: the same board state always produces the same FEN.
func (g *Game) ExportFEN() string {
	return fen.Encode(g.inner.Board())
}

// --- MoveResult wrapping ---

// MoveResult is the complete output of a move submission.
type MoveResult struct {
	Status          MoveStatus
	IsAccepted      bool
	NewGameState    *Game          // Non-nil iff IsAccepted
	RejectionReason *MoveRejection // Non-nil iff not accepted
	DrawDecision    *DrawDecision  // Non-nil iff draw claim was processed
}

func wrapResult(inner *domain.MoveResult) *MoveResult {
	r := &MoveResult{
		Status:          inner.Status,
		IsAccepted:      inner.IsAccepted,
		RejectionReason: inner.RejectionReason,
		DrawDecision:    inner.DrawDecision,
	}
	if inner.NewGameState != nil {
		r.NewGameState = &Game{inner: inner.NewGameState}
	}
	return r
}

// --- Mutations ---

// SubmitMove processes a move in UCI notation.
// Returns a *MoveResult with the outcome; if accepted, NewGameState is the updated game.
func (g *Game) SubmitMove(notation string) *MoveResult {
	return wrapResult(g.inner.SubmitMove(notation))
}

// ClaimDraw attempts to claim a draw by threefold repetition or 50-move rule.
func (g *Game) ClaimDraw(claimType DrawClaimType) *MoveResult {
	return wrapResult(g.inner.ClaimDraw(claimType))
}

// Resign ends the game immediately with the opponent declared as winner.
func (g *Game) Resign(resigningColor Color) *MoveResult {
	return wrapResult(g.inner.Resign(resigningColor))
}

// --- Factory functions ---

// NewGame creates a new chess game in the standard starting position.
func NewGame(gameID string) *Game {
	return &Game{inner: domain.NewGame(gameID)}
}

// NewGameFromFEN restores a game from a FEN string.
// Returns an error if the FEN is malformed or represents an illegal position.
func NewGameFromFEN(gameID string, fenString string) (*Game, error) {
	board, err := fen.Decode(fenString)
	if err != nil {
		return nil, err
	}
	return &Game{inner: domain.NewGameFromFEN(gameID, board)}, nil
}
