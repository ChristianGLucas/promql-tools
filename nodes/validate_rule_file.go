package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ValidateRuleFile checks a rule file's structure: the document decodes,
// every group has a name (and no two groups share one), and every rule has
// exactly one of alert/record, a valid expr, and (for alerting rules) valid
// for/keep_firing_for durations and label names. Returns every problem
// found, not just the first.
func ValidateRuleFile(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.RuleFileValidation, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	if !r.Valid {
		return &gen.RuleFileValidation{
			Valid:  false,
			Errors: []*gen.ParseError{toGenError(r.Error)},
		}, nil
	}

	ruleCount := 0
	for _, g := range r.Groups {
		ruleCount += len(g.Rules)
	}

	return &gen.RuleFileValidation{
		Valid:      len(r.RuleErrors) == 0,
		Errors:     toGenErrors(r.RuleErrors),
		GroupCount: int32(len(r.Groups)),
		RuleCount:  int32(ruleCount),
	}, nil
}
