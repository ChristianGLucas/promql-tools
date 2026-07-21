package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestValidateQuery_Valid(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ValidateQuery(ctx, ax, &gen.PromQLQuery{Query: `histogram_quantile(0.95, rate(request_duration_seconds_bucket[5m]))`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if got.Error != nil {
		t.Errorf("expected nil Error on a valid query, got %+v", got.Error)
	}
}

func TestValidateQuery_Invalid(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// Two binary operators in a row with no operand between them.
	got, err := nodes.ValidateQuery(ctx, ax, &gen.PromQLQuery{Query: `up + + `})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for a dangling binary operator")
	}
	if got.Error == nil || got.Error.Code != "INVALID_SYNTAX" {
		t.Errorf("Error = %+v, want Code=INVALID_SYNTAX", got.Error)
	}
}

func TestValidateQuery_Empty(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ValidateQuery(ctx, ax, &gen.PromQLQuery{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for an empty query string")
	}
	if got.Error == nil {
		t.Fatal("expected a non-nil Error for an empty query")
	}
}
