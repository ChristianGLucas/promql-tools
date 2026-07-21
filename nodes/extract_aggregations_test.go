package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractAggregations_ByWithoutAndNoClause(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	q := `topk(5, sum without (instance) (rate(x[5m]))) + sum(y)`
	got, err := nodes.ExtractAggregations(ctx, ax, &gen.PromQLQuery{Query: q})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Aggregations) != 3 {
		t.Fatalf("Aggregations = %+v, want 3 (topk, sum-without, sum)", got.Aggregations)
	}
	var topkCount, sumWithoutCount, plainSumCount int
	for _, a := range got.Aggregations {
		switch {
		case a.Op == "topk":
			topkCount++
			if a.Without || a.HasGrouping {
				t.Errorf("topk aggregation = %+v, want without=false hasGrouping=false (no by/without clause)", a)
			}
		case a.Op == "sum" && a.Without:
			sumWithoutCount++
			if len(a.GroupingLabels) != 1 || a.GroupingLabels[0] != "instance" {
				t.Errorf("sum-without aggregation = %+v, want grouping=[instance]", a)
			}
		case a.Op == "sum" && !a.Without:
			plainSumCount++
			if a.HasGrouping {
				t.Errorf("plain sum(y) aggregation = %+v, want hasGrouping=false", a)
			}
		default:
			t.Errorf("unexpected aggregation %+v", a)
		}
	}
	if topkCount != 1 || sumWithoutCount != 1 || plainSumCount != 1 {
		t.Errorf("counts: topk=%d sum-without=%d plain-sum=%d, want 1 each", topkCount, sumWithoutCount, plainSumCount)
	}
}

func TestExtractAggregations_ExplicitEmptyByIsGroupingPresent(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ExtractAggregations(ctx, ax, &gen.PromQLQuery{Query: `sum by () (up)`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Aggregations) != 1 {
		t.Fatalf("Aggregations = %+v, want 1", got.Aggregations)
	}
	agg := got.Aggregations[0]
	// "by ()" is an explicit, empty grouping clause — distinct from no
	// clause at all, even though both leave GroupingLabels empty.
	if !agg.HasGrouping {
		t.Error("HasGrouping = false, want true for an explicit 'by ()'")
	}
	if agg.Without {
		t.Error("Without = true, want false for a 'by' clause")
	}
	if len(agg.GroupingLabels) != 0 {
		t.Errorf("GroupingLabels = %v, want empty", agg.GroupingLabels)
	}
}
