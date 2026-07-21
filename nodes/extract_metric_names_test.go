package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractMetricNames_MultipleSelectorsAndImplicitName(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// "up" and "node_load1" appear as literal selectors; the third operand
	// names its metric only via an explicit __name__ matcher, and
	// "up" repeats — the result must be deduplicated, first-occurrence order.
	q := `up{job="a"} or node_load1 or {__name__="up"}`
	got, err := nodes.ExtractMetricNames(ctx, ax, &gen.PromQLQuery{Query: q})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	want := []string{"up", "node_load1"}
	if len(got.Names) != len(want) {
		t.Fatalf("Names = %v, want %v", got.Names, want)
	}
	for i, w := range want {
		if got.Names[i] != w {
			t.Errorf("Names[%d] = %q, want %q", i, got.Names[i], w)
		}
	}
}

func TestExtractMetricNames_NoLiteralMetric(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// A regex __name__ matcher names no single literal metric.
	got, err := nodes.ExtractMetricNames(ctx, ax, &gen.PromQLQuery{Query: `{__name__=~"job:.*"}`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Names) != 0 {
		t.Errorf("Names = %v, want empty (only a regex __name__ matcher present)", got.Names)
	}
}

func TestExtractMetricNames_SyntaxError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ExtractMetricNames(ctx, ax, &gen.PromQLQuery{Query: `sum(`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for an unclosed call")
	}
	if got.Error == nil {
		t.Fatal("expected a non-nil Error")
	}
	if len(got.Names) != 0 {
		t.Errorf("Names = %v, want empty on a parse failure", got.Names)
	}
}
