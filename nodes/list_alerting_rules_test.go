package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestListAlertingRules_OnlyAlertsReturned(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ListAlertingRules(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Rules) != 1 {
		t.Fatalf("Rules = %+v, want exactly 1 alerting rule (the recording rule must be excluded)", got.Rules)
	}
	r := got.Rules[0]
	if r.Group != "example" || r.Alert != "HighErrorRate" {
		t.Errorf("rule = {group:%q alert:%q}, want {group:example alert:HighErrorRate}", r.Group, r.Alert)
	}
	if r.ForDuration != "10m" {
		t.Errorf("ForDuration = %q, want 10m", r.ForDuration)
	}
	if r.Expr != `sum(rate(http_requests_total{code=~"5.."}[5m])) by (job) > 0.05` {
		t.Errorf("Expr = %q, unexpected", r.Expr)
	}
	if r.Labels["severity"] != "page" {
		t.Errorf("Labels[severity] = %q, want page", r.Labels["severity"])
	}
	if r.Annotations["summary"] != "High error rate" {
		t.Errorf("Annotations[summary] = %q, want %q", r.Annotations["summary"], "High error rate")
	}
}

func TestListAlertingRules_NoAlerts(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ListAlertingRules(ctx, ax, &gen.RuleFile{Yaml: "groups:\n- name: g\n  rules:\n  - record: r\n    expr: up\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Rules) != 0 {
		t.Errorf("Rules = %+v, want empty (file has only a recording rule)", got.Rules)
	}
}
