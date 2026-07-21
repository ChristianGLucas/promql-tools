package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ListRecordingRules returns every recording rule (`record:` set) across
// every group in a rule file: record name, expr, and labels, each tagged
// with its owning group.
func ListRecordingRules(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.RecordingRules, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	out := &gen.RecordingRules{Valid: r.Valid, Error: toGenError(r.Error)}
	if !r.Valid {
		return out, nil
	}
	for _, g := range r.Groups {
		for _, rule := range g.Rules {
			if rule.IsAlerting || rule.Record == "" {
				continue
			}
			out.Rules = append(out.Rules, &gen.RecordingRule{
				Group:  g.Name,
				Record: rule.Record,
				Expr:   rule.Expr,
				Labels: rule.Labels,
			})
		}
	}
	return out, nil
}
