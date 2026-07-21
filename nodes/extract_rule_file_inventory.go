package nodes

import (
	"context"
	"sort"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractRuleFileInventory unions every metric name and label matcher
// referenced across every rule's expr in a rule file, deduplicated and
// sorted, for a dependency/coverage audit ("which metrics does this alert
// file depend on").
func ExtractRuleFileInventory(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.RuleFileInventory, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	out := &gen.RuleFileInventory{Valid: r.Valid, Error: toGenError(r.Error)}
	if !r.Valid {
		return out, nil
	}

	metricSet := map[string]struct{}{}
	type matcherKey struct{ label, op, value, ctx string }
	matcherSet := map[matcherKey]*gen.LabelMatcher{}

	for _, g := range r.Groups {
		for _, rule := range g.Rules {
			if rule.Expr == "" {
				continue
			}
			a := pq.Analyze(rule.Expr)
			if !a.Valid {
				continue
			}
			for _, m := range a.Metrics {
				metricSet[m] = struct{}{}
			}
			for _, m := range a.Matchers {
				k := matcherKey{m.Label, m.Op, m.Value, m.MetricContext}
				if _, ok := matcherSet[k]; !ok {
					matcherSet[k] = toGenMatcher(m)
				}
			}
		}
	}

	for m := range metricSet {
		out.MetricNames = append(out.MetricNames, m)
	}
	sort.Strings(out.MetricNames)

	for _, m := range matcherSet {
		out.LabelMatchers = append(out.LabelMatchers, m)
	}
	sort.Slice(out.LabelMatchers, func(i, j int) bool {
		a, b := out.LabelMatchers[i], out.LabelMatchers[j]
		if a.MetricContext != b.MetricContext {
			return a.MetricContext < b.MetricContext
		}
		if a.Label != b.Label {
			return a.Label < b.Label
		}
		if a.Op != b.Op {
			return a.Op < b.Op
		}
		return a.Value < b.Value
	})

	return out, nil
}
