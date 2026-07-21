package nodes_test

import (
	"context"
	"strings"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestParseRuleFile_Valid(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ParseRuleFile(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.RuleErrors) != 0 {
		t.Errorf("RuleErrors = %+v, want none", got.RuleErrors)
	}
	if len(got.Groups) != 1 {
		t.Fatalf("Groups = %+v, want 1 group", got.Groups)
	}
	g := got.Groups[0]
	if g.Name != "example" || g.Interval != "30s" {
		t.Errorf("group = {name:%q interval:%q}, want {name:example interval:30s}", g.Name, g.Interval)
	}
	if len(g.Rules) != 2 {
		t.Fatalf("Rules = %+v, want 2 rules", g.Rules)
	}
	alert, record := g.Rules[0], g.Rules[1]
	if !alert.IsAlerting || alert.Alert != "HighErrorRate" || alert.Record != "" {
		t.Errorf("rule[0] = %+v, want the HighErrorRate alerting rule", alert)
	}
	if alert.ForDuration != "10m" {
		t.Errorf("rule[0].ForDuration = %q, want 10m", alert.ForDuration)
	}
	if alert.Labels["severity"] != "page" {
		t.Errorf("rule[0].Labels[severity] = %q, want page", alert.Labels["severity"])
	}
	if alert.Annotations["summary"] != "High error rate" {
		t.Errorf("rule[0].Annotations[summary] = %q, want %q", alert.Annotations["summary"], "High error rate")
	}
	if record.IsAlerting || record.Record != "job:http_requests:rate5m" {
		t.Errorf("rule[1] = %+v, want the job:http_requests:rate5m recording rule", record)
	}
}

func TestParseRuleFile_MalformedYAML(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ParseRuleFile(ctx, ax, &gen.RuleFile{Yaml: "groups: [this is not\n  a valid: yaml: document"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for malformed YAML")
	}
	if got.Error == nil {
		t.Fatal("expected a non-nil top-level Error")
	}
	if len(got.Groups) != 0 {
		t.Errorf("Groups = %+v, want empty when the document itself fails to decode", got.Groups)
	}
}

func TestParseRuleFile_MissingGroupsKey(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ParseRuleFile(ctx, ax, &gen.RuleFile{Yaml: "not_groups: []\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false when 'groups' is missing")
	}
	if got.Error == nil || got.Error.Code != "INVALID_STRUCTURE" {
		t.Errorf("Error = %+v, want Code=INVALID_STRUCTURE", got.Error)
	}
}

func TestParseRuleFile_RuleLevelProblemsAreNonFatal(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// Rule 0 has neither alert nor record; rule 1 has a bad expr. The file
	// still decodes (valid=true) and both rules are still returned, with
	// each problem reported in rule_errors.
	yaml := `
groups:
- name: g
  rules:
  - expr: up
  - record: r
    expr: "sum("
`
	got, err := nodes.ParseRuleFile(ctx, ax, &gen.RuleFile{Yaml: yaml})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true (decode-level) even with rule-level problems, got error: %v", got.Error)
	}
	if len(got.RuleErrors) != 2 {
		t.Fatalf("RuleErrors = %+v, want 2 (missing alert/record, invalid expr)", got.RuleErrors)
	}
	if len(got.Groups) != 1 || len(got.Groups[0].Rules) != 2 {
		t.Fatalf("expected both rules still returned despite their problems, got %+v", got.Groups)
	}
}

func TestParseRuleFile_OversizedInput(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	huge := "groups: []\n# " + strings.Repeat("x", 300*1024)
	got, err := nodes.ParseRuleFile(ctx, ax, &gen.RuleFile{Yaml: huge})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false for an oversized rule file")
	}
	if got.Error == nil || got.Error.Code != "TOO_LARGE" {
		t.Errorf("Error = %+v, want Code=TOO_LARGE", got.Error)
	}
}
