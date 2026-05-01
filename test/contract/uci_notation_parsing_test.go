package contract_test

import (
	"testing"

	"github.com/ajedrez4/ajedrez4-common/internal/domain"
)

// T023: UCI notation parsing

func TestUCINotationParsing(t *testing.T) {
	tests := []struct {
		notation   string
		from, to   string
		promotion  *domain.PieceType
		expectFail bool
	}{
		{"e2e4", "e2", "e4", nil, false},
		{"e1g1", "e1", "g1", nil, false},
		{"e7e8q", "e7", "e8", ptPtr(domain.Queen), false},
		{"a7a8r", "a7", "a8", ptPtr(domain.Rook), false},
		{"d7d8b", "d7", "d8", ptPtr(domain.Bishop), false},
		{"c7c8n", "c7", "c8", ptPtr(domain.Knight), false},
		{"e2", "", "", nil, true},          // too short
		{"e2e9", "", "", nil, true},        // invalid rank
		{"z2e4", "", "", nil, true},        // invalid file
		{"E2E4", "", "", nil, true},        // uppercase not accepted
		{"e2e4k", "", "", nil, true},       // invalid promotion piece
	}

	for _, tt := range tests {
		m, errCode := domain.ParseUCIMove(tt.notation)
		if tt.expectFail {
			if errCode == "" {
				t.Errorf("ParseUCIMove(%q): expected failure but got move %v", tt.notation, m)
			}
			continue
		}
		if errCode != "" {
			t.Errorf("ParseUCIMove(%q): unexpected error %q", tt.notation, errCode)
			continue
		}
		if m.FromSquare.String() != tt.from || m.ToSquare.String() != tt.to {
			t.Errorf("ParseUCIMove(%q): got %s->%s, want %s->%s",
				tt.notation, m.FromSquare.String(), m.ToSquare.String(), tt.from, tt.to)
		}
		if tt.promotion == nil && m.PromotionPiece != nil {
			t.Errorf("ParseUCIMove(%q): unexpected promotion %v", tt.notation, *m.PromotionPiece)
		}
		if tt.promotion != nil && (m.PromotionPiece == nil || *m.PromotionPiece != *tt.promotion) {
			got := "nil"
			if m.PromotionPiece != nil {
				got = m.PromotionPiece.String()
			}
			t.Errorf("ParseUCIMove(%q): promotion got=%s, want=%s", tt.notation, got, (*tt.promotion).String())
		}
	}
}

func ptPtr(pt domain.PieceType) *domain.PieceType {
	return &pt
}
