package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractRuleExpressions returns every rule's PromQL `expr`, tagged with
// its owning group, rule name, and alerting/recording kind, plus whether
// that expression itself parses — so each one can be fed independently
// into ParseQuery/ExtractMetricNames/etc. for per-expression analysis.
func ExtractRuleExpressions(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.RuleExpressions, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	out := &gen.RuleExpressions{Valid: r.Valid, Error: toGenError(r.Error)}
	if !r.Valid {
		return out, nil
	}
	for _, g := range r.Groups {
		for _, rule := range g.Rules {
			name := rule.Alert
			if !rule.IsAlerting {
				name = rule.Record
			}
			exprValid, exprErr := pq.ValidateExpr(rule.Expr)
			out.Expressions = append(out.Expressions, &gen.RuleExpression{
				Group:      g.Name,
				RuleName:   name,
				IsAlerting: rule.IsAlerting,
				Expr:       rule.Expr,
				ExprValid:  exprValid,
				ExprError:  toGenError(exprErr),
			})
		}
	}
	return out, nil
}
