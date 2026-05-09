package expense

import (
	"testing"
	"time"

	"go-auth-service/internal/domain"
)

func TestBuildSplitsEqual(t *testing.T) {
	input := CreateExpenseInput{
		AmountCents: 1001,
		SplitMode:   domain.SplitModeEqual,
		IncurredAt:  time.Now(),
		Participants: []SplitInput{
			{UserID: "alice"},
			{UserID: "bob"},
			{UserID: "charlie"},
		},
	}

	splits, err := buildSplits(input, map[string]bool{"alice": true, "bob": true, "charlie": true}, []string{"alice", "bob", "charlie"})
	if err != nil {
		t.Fatalf("buildSplits returned error: %v", err)
	}

	if len(splits) != 3 {
		t.Fatalf("expected 3 splits, got %d", len(splits))
	}

	if splits[0].ShareAmountCents != 334 || splits[1].ShareAmountCents != 334 || splits[2].ShareAmountCents != 333 {
		t.Fatalf("unexpected equal split allocation: %+v", splits)
	}
}

func TestBuildSplitsCustomRejectsMismatch(t *testing.T) {
	input := CreateExpenseInput{
		AmountCents: 1000,
		SplitMode:   domain.SplitModeCustom,
		Participants: []SplitInput{
			{UserID: "alice", ShareAmountCents: 400},
			{UserID: "bob", ShareAmountCents: 500},
		},
	}

	if _, err := buildSplits(input, map[string]bool{"alice": true, "bob": true}, []string{"alice", "bob"}); err == nil {
		t.Fatal("expected custom split validation error, got nil")
	}
}

func TestSuggestSettlements(t *testing.T) {
	balances := map[string]int64{
		"alice":   1000,
		"bob":     -400,
		"charlie": -600,
	}

	settlements := suggestSettlements(balances)
	if len(settlements) != 2 {
		t.Fatalf("expected 2 settlement suggestions, got %d", len(settlements))
	}

	if settlements[0].ToUserID != "alice" || settlements[0].AmountCents != 600 {
		t.Fatalf("unexpected first settlement: %+v", settlements[0])
	}

	if settlements[1].ToUserID != "alice" || settlements[1].AmountCents != 400 {
		t.Fatalf("unexpected second settlement: %+v", settlements[1])
	}
}
