package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractRuleExpressions_BothRulesValid(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ExtractRuleExpressions(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Expressions) != 2 {
		t.Fatalf("Expressions = %+v, want 2", got.Expressions)
	}
	alert, record := got.Expressions[0], got.Expressions[1]
	if !alert.IsAlerting || alert.RuleName != "HighErrorRate" || !alert.ExprValid || alert.ExprError != nil {
		t.Errorf("expressions[0] = %+v, want a valid HighErrorRate alerting expression", alert)
	}
	if record.IsAlerting || record.RuleName != "job:http_requests:rate5m" || !record.ExprValid {
		t.Errorf("expressions[1] = %+v, want a valid job:http_requests:rate5m recording expression", record)
	}
	// Feed one extracted expr independently into ParseQuery — the
	// documented composition path — and confirm it is analyzable there too.
	parsed, err := nodes.ParseQuery(ctx, ax, &gen.PromQLQuery{Query: record.Expr})
	if err != nil || !parsed.Valid {
		t.Fatalf("extracted expr %q did not independently parse: %v / %v", record.Expr, err, parsed.GetError())
	}
	if len(parsed.MetricNames) != 1 || parsed.MetricNames[0] != "http_requests_total" {
		t.Errorf("re-parsed expr metrics = %v, want [http_requests_total]", parsed.MetricNames)
	}
}

func TestExtractRuleExpressions_InvalidExprIsFlaggedNotDropped(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	yaml := "groups:\n- name: g\n  rules:\n  - record: bad\n    expr: \"sum(\"\n"
	got, err := nodes.ExtractRuleExpressions(ctx, ax, &gen.RuleFile{Yaml: yaml})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true (decode-level), got error: %v", got.Error)
	}
	if len(got.Expressions) != 1 {
		t.Fatalf("Expressions = %+v, want 1 (the rule with the bad expr is still returned)", got.Expressions)
	}
	e := got.Expressions[0]
	if e.ExprValid || e.ExprError == nil {
		t.Errorf("expressions[0] = %+v, want ExprValid=false with a non-nil ExprError", e)
	}
}
