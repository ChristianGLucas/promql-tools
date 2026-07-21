package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestFormatQuery_CanonicalizesWhitespaceAndMatcherOrder(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// Deliberately messy spacing/matcher order; the parser's own printer
	// re-serializes matchers alphabetically and normalizes whitespace —
	// this is the exact known behavior of parser.Prettify/String, verified
	// independently against the library's source (printer.go sorts
	// LabelMatchers by name).
	got, err := nodes.FormatQuery(ctx, ax, &gen.PromQLQuery{Query: `sum(  rate( x{ b="2",a="1" } [5m] )  )`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	want := `sum(rate(x{a="1",b="2"}[5m]))`
	if got.Formatted != want {
		t.Errorf("Formatted = %q, want %q", got.Formatted, want)
	}
}

func TestFormatQuery_InvalidQuery(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.FormatQuery(ctx, ax, &gen.PromQLQuery{Query: `sum(`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false")
	}
	if got.Formatted != "" {
		t.Errorf("Formatted = %q, want empty on a parse failure", got.Formatted)
	}
	if got.Error == nil {
		t.Error("expected a non-nil Error")
	}
}
