package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractRanges_PlainRangeAndSubquery(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	q := `rate(x[5m]) + avg_over_time(rate(y[1m])[30m:1m])`
	got, err := nodes.ExtractRanges(ctx, ax, &gen.PromQLQuery{Query: q})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Ranges) != 3 {
		t.Fatalf("Ranges = %+v, want 3 (x[5m], y[1m], subquery [30m:1m])", got.Ranges)
	}
	var plain5m, plain1m, subquery30m int
	for _, r := range got.Ranges {
		switch {
		case !r.IsSubquery && r.Duration == "5m":
			plain5m++
			if r.DurationSeconds != 300 {
				t.Errorf("5m range seconds = %v, want 300", r.DurationSeconds)
			}
		case !r.IsSubquery && r.Duration == "1m":
			plain1m++
		case r.IsSubquery && r.Duration == "30m":
			subquery30m++
			if r.Step != "1m" {
				t.Errorf("subquery step = %q, want 1m", r.Step)
			}
		default:
			t.Errorf("unexpected range %+v", r)
		}
	}
	if plain5m != 1 || plain1m != 1 || subquery30m != 1 {
		t.Errorf("counts: 5m=%d 1m=%d subquery30m=%d, want 1 each", plain5m, plain1m, subquery30m)
	}
}

func TestExtractRanges_SubqueryDefaultStep(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ExtractRanges(ctx, ax, &gen.PromQLQuery{Query: `avg_over_time(x[30m:])`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Ranges) != 1 || !got.Ranges[0].IsSubquery || got.Ranges[0].Step != "" {
		t.Errorf("Ranges = %+v, want one subquery with an empty (default) step", got.Ranges)
	}
}
