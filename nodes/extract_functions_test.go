package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractFunctions_NestedCallsWithArgCounts(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	q := `histogram_quantile(0.95, rate(request_duration_seconds_bucket[5m]))`
	got, err := nodes.ExtractFunctions(ctx, ax, &gen.PromQLQuery{Query: q})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Functions) != 2 {
		t.Fatalf("Functions = %+v, want 2 calls (histogram_quantile, rate)", got.Functions)
	}
	byName := map[string]int32{}
	for _, f := range got.Functions {
		byName[f.Name] = f.ArgCount
	}
	if byName["histogram_quantile"] != 2 {
		t.Errorf("histogram_quantile arg_count = %d, want 2", byName["histogram_quantile"])
	}
	if byName["rate"] != 1 {
		t.Errorf("rate arg_count = %d, want 1", byName["rate"])
	}
}

func TestExtractFunctions_AggregationIsNotAFunction(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// sum(...) is an aggregation, a distinct PromQL construct from a
	// function call — it must not appear here (see ExtractAggregations).
	got, err := nodes.ExtractFunctions(ctx, ax, &gen.PromQLQuery{Query: `sum(up)`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Functions) != 0 {
		t.Errorf("Functions = %+v, want empty (sum is an aggregation, not a function call)", got.Functions)
	}
}
