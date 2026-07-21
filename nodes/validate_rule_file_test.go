package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestValidateRuleFile_Valid(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ValidateRuleFile(ctx, ax, &gen.RuleFile{Yaml: validRuleFileFixture})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got errors: %+v", got.Errors)
	}
	if len(got.Errors) != 0 {
		t.Errorf("Errors = %+v, want none", got.Errors)
	}
	if got.GroupCount != 1 {
		t.Errorf("GroupCount = %d, want 1", got.GroupCount)
	}
	if got.RuleCount != 2 {
		t.Errorf("RuleCount = %d, want 2", got.RuleCount)
	}
}

func TestValidateRuleFile_MultipleStructuralProblems(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// Rule 0: neither alert nor record. Rule 1: both alert and record, plus
	// a recording-only field (annotations) improperly set alongside record
	// — wait, record+alert both set already triggers one error on its own;
	// keep this rule minimal and add a second, separately-broken rule for a
	// distinct violation (a recording rule that sets 'for').
	yaml := `
groups:
- name: g
  rules:
  - expr: up
  - record: r
    expr: up
    for: 5m
`
	got, err := nodes.ValidateRuleFile(ctx, ax, &gen.RuleFile{Yaml: yaml})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false")
	}
	if len(got.Errors) != 2 {
		t.Fatalf("Errors = %+v, want 2 (missing alert/record on rule 0; 'for' on a recording rule at rule 1)", got.Errors)
	}
	if got.GroupCount != 1 || got.RuleCount != 2 {
		t.Errorf("counts = {groups:%d rules:%d}, want {groups:1 rules:2} (counts still reported despite errors)", got.GroupCount, got.RuleCount)
	}
}

func TestValidateRuleFile_FatalDecodeError(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	got, err := nodes.ValidateRuleFile(ctx, ax, &gen.RuleFile{Yaml: "not_groups: 1\n"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got.Valid {
		t.Fatal("expected valid=false")
	}
	if len(got.Errors) != 1 || got.Errors[0].Code != "INVALID_STRUCTURE" {
		t.Errorf("Errors = %+v, want a single INVALID_STRUCTURE error", got.Errors)
	}
	if got.GroupCount != 0 || got.RuleCount != 0 {
		t.Errorf("counts = {groups:%d rules:%d}, want zero on a fatal decode error", got.GroupCount, got.RuleCount)
	}
}
