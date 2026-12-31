package contextmgr

import (
	"context"
	"strings"
	"testing"

	"github.com/patrikcze/llmtui/internal/provider"
)

func TestPOC69_SummaryOverBudget(t *testing.T) {
	const budget = 20
	o, err := HeuristicSummarizer{}.Summarize(context.Background(), SummaryInput{MaxTokens: budget, Messages: []provider.Message{{Role: provider.RoleUser, Content: strings.Repeat("word ", 400)}}})
	if err != nil {
		t.Fatal(err)
	}
	n := provider.EstimateTokens(o.Summary)
	if n <= budget {
		t.Fatalf("NOT REPRODUCED %d", n)
	}
	t.Logf("PROVEN: budget %d tokens, summary has %d", budget, n)
}
