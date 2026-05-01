# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [1.0.0] - Unreleased

### Added

**Core Game Engine**
- `NewGame(gameID string) *Game` — create a game in standard starting position
- `NewGameFromFEN(gameID, fenString string) (*Game, error)` — restore game from FEN
- `(*Game).SubmitMove(notation string) *MoveResult` — submit a UCI move, receive immutable new state
- `(*Game).ClaimDraw(claimType DrawClaimType) *MoveResult` — claim draw by threefold repetition or 50-move rule
- `(*Game).Resign(resigningColor Color) *MoveResult` — end game by resignation
- `(*Game).ExportFEN() string` — export current position as FEN string

**Game State Accessors**
- `ID()`, `Status()`, `ActivePlayer()`, `Board()`, `LastMove()`, `MoveHistory()`, `Outcome()`

**Rule Enforcement**
- Full legal move validation: pawn moves, captures, promotion, en passant, castling
- Check, checkmate, and stalemate detection
- Insufficient material detection (K vs K, K+B vs K, K+N vs K, K+B vs K+B same-color bishops)
- 50-move rule and threefold repetition draw claim eligibility tracking

**FEN Support**
- FEN encoder: `internal/adapters/fen.Encode(BoardState) string`
- FEN decoder: `internal/adapters/fen.Decode(string) (BoardState, error)`
- FEN validator: `internal/adapters/fen.Validate(string) error`

**Type System**
- `Color` (White, Black, NoColor)
- `PieceType` (King, Queen, Rook, Bishop, Knight, Pawn)
- `Square` (file 0-7, rank 0-7), UCI notation parsing/formatting
- `Piece` (Color + PieceType)
- `BoardState` — immutable snapshot including castling rights, en passant, move counters
- `Move` — UCI notation command with optional promotion piece
- `MoveResult` — complete outcome: status, new game state, rejection reason, draw decision
- `GameStatus` enum and `GameOutcome` struct
- `MoveRejection` with typed error codes

**Architecture**
- Clean architecture: `internal/domain` → `internal/adapters` → root public API
- Immutable state transitions: every operation returns a new `*Game`, original unchanged
- Thread-safe by design (no internal mutation)
- Zero external dependencies (pure Go)

### Move Notation

UCI coordinate notation: `"e2e4"`, `"e7e8q"`, `"e1g1"` (castling)

### Error Codes

| Code | Meaning |
|------|---------|
| `illegal_move` | Move is not legal in current position |
| `no_piece_on_square` | No piece on the from-square |
| `wrong_piece_color` | Piece belongs to opponent |
| `missing_promotion` | Pawn reaching last rank requires promotion piece |
| `invalid_promotion_piece` | Cannot promote to king or pawn |
| `invalid_notation` | UCI notation malformed |
| `draw_claim_ineligible` | Draw condition has not been met |
