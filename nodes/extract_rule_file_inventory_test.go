package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractRuleFileInventory_UnionAcrossRules(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// Both rules in the fixture reference http_requests_total; only the
	// alerting rule's expr has a label matcher (code=~"5..").
	got, err := nodes.ExtractRuleFileInventory(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.MetricNames) != 1 || got.MetricNames[0] != "http_requests_total" {
		t.Errorf("MetricNames = %v, want [http_requests_total] (deduplicated across both rules)", got.MetricNames)
	}
	if len(got.LabelMatchers) != 1 {
		t.Fatalf("LabelMatchers = %+v, want 1", got.LabelMatchers)
	}
	m := got.LabelMatchers[0]
	if m.Label != "code" || m.Op != "=~" || m.Value != "5.." || m.MetricContext != "http_requests_total" {
		t.Errorf("LabelMatchers[0] = %+v, want {label:code op:=~ value:5.. metric_context:http_requests_total}", m)
	}
}

func TestExtractRuleFileInventory_MultipleMetricsDeduplicatedAndSorted(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	yaml := `
groups:
- name: g
  rules:
  - record: r1
    expr: up + node_load1
  - record: r2
    expr: up{job="x"}
`
	got, err := nodes.ExtractRuleFileInventory(ctx, ax, &gen.RuleFile{Yaml: yaml})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	want := []string{"node_load1", "up"} // sorted
	if len(got.MetricNames) != len(want) {
		t.Fatalf("MetricNames = %v, want %v", got.MetricNames, want)
	}
	for i, w := range want {
		if got.MetricNames[i] != w {
			t.Errorf("MetricNames[%d] = %q, want %q (expected sorted order)", i, got.MetricNames[i], w)
		}
	}
}
