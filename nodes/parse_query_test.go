package nodes_test

import (
	"context"
	"strings"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

// TestParseQuery_ValidQuery is the independent-oracle test: every expected
// field below was hand-derived from PromQL's published grammar/semantics
// for this exact query, not by running this package's own code and
// recording whatever it printed.
func TestParseQuery_ValidQuery(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)
	input := &gen.PromQLQuery{Query: `sum(rate(http_requests_total{job="api",code=~"5.."}[5m])) by (job)`}

	got, err := nodes.ParseQuery(ctx, ax, input)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if got.Error != nil {
		t.Errorf("expected no error on a valid query, got %+v", got.Error)
	}
	if got.ResultType != gen.ResultType_INSTANT_VECTOR {
		t.Errorf("ResultType = %v, want INSTANT_VECTOR (top-level sum() aggregation)", got.ResultType)
	}
	if len(got.MetricNames) != 1 || got.MetricNames[0] != "http_requests_total" {
		t.Errorf("MetricNames = %v, want [http_requests_total]", got.MetricNames)
	}
	if len(got.LabelMatchers) != 2 {
		t.Fatalf("LabelMatchers = %+v, want 2 matchers (job=, code=~)", got.LabelMatchers)
	}
	byLabel := map[string]*gen.LabelMatcher{}
	for _, m := range got.LabelMatchers {
		byLabel[m.Label] = m
	}
	if m := byLabel["job"]; m == nil || m.Op != "=" || m.Value != "api" || m.MetricContext != "http_requests_total" {
		t.Errorf("job matcher = %+v, want {label:job op:= value:api metric_context:http_requests_total}", m)
	}
	if m := byLabel["code"]; m == nil || m.Op != "=~" || m.Value != "5.." || m.MetricContext != "http_requests_total" {
		t.Errorf("code matcher = %+v, want {label:code op:=~ value:5.. metric_context:http_requests_total}", m)
	}
	if len(got.Functions) != 1 || got.Functions[0].Name != "rate" || got.Functions[0].ArgCount != 1 {
		t.Errorf("Functions = %+v, want [{rate argCount:1}]", got.Functions)
	}
	if len(got.Aggregations) != 1 {
		t.Fatalf("Aggregations = %+v, want 1 aggregation", got.Aggregations)
	}
	agg := got.Aggregations[0]
	if agg.Op != "sum" || agg.Without || !agg.HasGrouping || len(agg.GroupingLabels) != 1 || agg.GroupingLabels[0] != "job" {
		t.Errorf("Aggregations[0] = %+v, want {op:sum without:false hasGrouping:true grouping:[job]}", agg)
	}
	if len(got.Ranges) != 1 || got.Ranges[0].Duration != "5m" || got.Ranges[0].DurationSeconds != 300 || got.Ranges[0].IsSubquery {
		t.Errorf("Ranges = %+v, want [{duration:5m seconds:300 isSubquery:false}]", got.Ranges)
	}
	if got.Formatted == "" {
		t.Error("Formatted is empty for a valid query")
	}
	// Round-trip invariant: the formatted text must itself parse to the
	// same metric set (checks Formatted is not merely non-empty but
	// actually a faithful re-rendering).
	reformatted, err := nodes.ParseQuery(ctx, ax, &gen.PromQLQuery{Query: got.Formatted})
	if err != nil || !reformatted.Valid {
		t.Fatalf("Formatted output %q did not itself parse: %v / %v", got.Formatted, err, reformatted.GetError())
	}
	if len(reformatted.MetricNames) != 1 || reformatted.MetricNames[0] != "http_requests_total" {
		t.Errorf("re-parsed Formatted metrics = %v, want [http_requests_total]", reformatted.MetricNames)
	}
}

// TestParseQuery_SyntaxError is the error-path test: a malformed query must
// return a structured error with an exact, hand-counted 1-based line/column
// — never a crash, never a silently-empty success.
func TestParseQuery_SyntaxError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)
	// `up{job="a"` — 10 bytes, unterminated brace. The parser reports the
	// failure at the end of input, i.e. byte offset 10 (0-based) -> column
	// 11 (1-based), still on line 1.
	input := &gen.PromQLQuery{Query: `up{job="a"`}

	got, err := nodes.ParseQuery(ctx, ax, input)
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for an unterminated brace")
	}
	if got.Error == nil {
		t.Fatal("expected a non-nil Error when valid=false")
	}
	if got.Error.Code != "INVALID_SYNTAX" {
		t.Errorf("Error.Code = %q, want INVALID_SYNTAX", got.Error.Code)
	}
	if got.Error.Line != 1 || got.Error.Column != 11 {
		t.Errorf("Error position = %d:%d, want 1:11", got.Error.Line, got.Error.Column)
	}
	if got.Error.Message == "" {
		t.Error("Error.Message is empty")
	}
	// Every other field must be its zero value when invalid.
	if got.Formatted != "" || got.ResultType != gen.ResultType_RESULT_TYPE_UNKNOWN || len(got.MetricNames) != 0 {
		t.Errorf("expected zero-value fields on an invalid parse, got Formatted=%q ResultType=%v MetricNames=%v",
			got.Formatted, got.ResultType, got.MetricNames)
	}
}

// TestParseQuery_OversizedInput exercises the 256 KB input bound: an
// oversized query is rejected with TOO_LARGE, never handed to the parser.
func TestParseQuery_OversizedInput(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)
	huge := "up" + strings.Repeat(" ", 300*1024)
	got, err := nodes.ParseQuery(ctx, ax, &gen.PromQLQuery{Query: huge})
	if err != nil {
		t.Fatalf("unexpected transport error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for an oversized query")
	}
	if got.Error == nil || got.Error.Code != "TOO_LARGE" {
		t.Errorf("Error = %+v, want Code=TOO_LARGE", got.Error)
	}
}
