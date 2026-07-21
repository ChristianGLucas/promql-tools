package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestListRecordingRules_OnlyRecordsReturned(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ListRecordingRules(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Rules) != 1 {
		t.Fatalf("Rules = %+v, want exactly 1 recording rule (the alerting rule must be excluded)", got.Rules)
	}
	r := got.Rules[0]
	if r.Group != "example" || r.Record != "job:http_requests:rate5m" {
		t.Errorf("rule = {group:%q record:%q}, want {group:example record:job:http_requests:rate5m}", r.Group, r.Record)
	}
	if r.Expr != `sum(rate(http_requests_total[5m])) by (job)` {
		t.Errorf("Expr = %q, unexpected", r.Expr)
	}
}

func TestListRecordingRules_NoRecords(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ListRecordingRules(ctx, ax, &gen.RuleFile{Yaml: "groups:\n- name: g\n  rules:\n  - alert: A\n    expr: up\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Rules) != 0 {
		t.Errorf("Rules = %+v, want empty (file has only an alerting rule)", got.Rules)
	}
}
