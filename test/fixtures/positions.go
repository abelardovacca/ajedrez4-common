// Package fixtures provides FEN test positions for chess library tests.
package fixtures

// Standard starting position FEN.
const StartingFEN = "rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1"

// After 1.e4 (King's pawn opening).
const E4FEN = "rnbqkbnr/pppppppp/8/8/4P3/8/PPPP1PPP/RNBQKBNR b KQkq e3 0 1"

// Scholar's mate position (White to deliver checkmate with Qh5#).
const ScholarsMateSetupFEN = "r1bqkb1r/pppp1Qpp/2n2n2/4p3/2B1P3/8/PPPP1PPP/RNB1K1NR b KQkq - 0 4"

// Checkmate position: fool's mate (Black delivers mate).
const FoolsMateFEN = "rnb1kbnr/pppp1ppp/8/4p3/6Pq/5P2/PPPPP2P/RNBQKBNR w KQkq - 1 3"

// Stalemate position (White to move, stalemate).
const StalemateFEN = "k7/8/1Q6/8/8/8/8/K7 b - - 0 1"

// Insufficient material: K vs K.
const KvKFEN = "8/8/4k3/8/8/3K4/8/8 w - - 0 1"

// Insufficient material: K+B vs K.
const KBvKFEN = "8/8/4k3/8/8/3K4/5B2/8 w - - 0 1"

// En passant available: after 1.e4 e5 2.e5 d5, White can play exd6.
const EnPassantFEN = "rnbqkbnr/ppp1pppp/8/3pP3/8/8/PPPP1PPP/RNBQKBNR w KQkq d6 0 3"

// Castling available: both sides can castle.
const CastlingFEN = "r3k2r/pppppppp/8/8/8/8/PPPPPPPP/R3K2R w KQkq - 0 1"

// Promotion available: white pawn on e7.
const PromotionFEN = "8/4P3/8/8/8/8/8/4K1k1 w - - 0 1"

// Fifty-move rule threshold (halfmove clock at 99, one move before claim).
const NearFiftyMoveFEN = "8/8/4k3/8/8/3K4/5R2/8 w - - 99 100"
