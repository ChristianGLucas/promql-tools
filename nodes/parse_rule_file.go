package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ParseRuleFile parses a Prometheus rule file (the YAML behind
// `rule_files:` / a PrometheusRule resource's `spec.groups`) into its
// groups and rules. Every rule's `expr` is itself PromQL-validated. A
// document that fails to decode at all (bad YAML, an unknown top-level
// field, or a missing `groups:` key) is reported as the fatal top-level
// error; a document that decodes but has a rule-level problem (a missing
// `expr`, neither/both of alert+record set, a bad duration) still returns
// every group and rule, with each problem listed in rule_errors.
func ParseRuleFile(ctx context.Context, ax axiom.Context, input *gen.RuleFile) (*gen.ParsedRuleFile, error) {
	r := pq.ParseRuleFile(input.GetYaml())
	out := &gen.ParsedRuleFile{Valid: r.Valid, Error: toGenError(r.Error)}
	if !r.Valid {
		return out, nil
	}
	out.Groups = toGenGroups(r.Groups)
	out.RuleErrors = toGenErrors(r.RuleErrors)
	return out, nil
}
