package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestDetectResultType_AllFourKinds(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	cases := []struct {
		query      string
		wantType   gen.ResultType
		wantString string
	}{
		{`up`, gen.ResultType_INSTANT_VECTOR, "instant_vector"},
		{`up[5m]`, gen.ResultType_RANGE_VECTOR, "range_vector"},
		{`1 + 1`, gen.ResultType_SCALAR, "scalar"},
		{`"a string"`, gen.ResultType_STRING, "string"},
	}
	for _, c := range cases {
		got, err := nodes.DetectResultType(ctx, ax, &gen.PromQLQuery{Query: c.query})
		if err != nil {
			t.Fatalf("query %q: unexpected error: %v", c.query, err)
		}
		if !got.Valid {
			t.Fatalf("query %q: expected valid=true, got error: %v", c.query, got.Error)
		}
		if got.ResultType != c.wantType {
			t.Errorf("query %q: ResultType = %v, want %v", c.query, got.ResultType, c.wantType)
		}
		if got.TypeString != c.wantString {
			t.Errorf("query %q: TypeString = %q, want %q", c.query, got.TypeString, c.wantString)
		}
	}
}

func TestDetectResultType_InvalidQuery(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.DetectResultType(ctx, ax, &gen.PromQLQuery{Query: `sum(`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false")
	}
	if got.ResultType != gen.ResultType_RESULT_TYPE_UNKNOWN {
		t.Errorf("ResultType = %v, want RESULT_TYPE_UNKNOWN on a parse failure", got.ResultType)
	}
}
