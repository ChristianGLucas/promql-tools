package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ListAlertingRules returns every alerting rule (`alert:` set) across every
// group in a rule file: alert name, expr, for-duration, keep_firing_for,
// labels, and annotations, each tagged with its owning group.
func ListAlertingRules(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.AlertingRules, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	out := &gen.AlertingRules{Valid: r.Valid, Error: toGenError(r.Error)}
	if !r.Valid {
		return out, nil
	}
	for _, g := range r.Groups {
		for _, rule := range g.Rules {
			if !rule.IsAlerting {
				continue
			}
			out.Rules = append(out.Rules, &gen.AlertingRule{
				Group:         g.Name,
				Alert:         rule.Alert,
				Expr:          rule.Expr,
				ForDuration:   rule.ForDuration,
				KeepFiringFor: rule.KeepFiringFor,
				Labels:        rule.Labels,
				Annotations:   rule.Annotations,
			})
		}
	}
	return out, nil
}
