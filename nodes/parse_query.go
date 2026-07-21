package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ParseQuery parses a PromQL query into its full structural analysis:
// validity, a canonical pretty-printed form, the inferred result type, and
// every metric name, label matcher, function call, aggregation, and
// range/subquery duration found in the expression. On a syntax error, valid
// is false and error carries the message plus 1-based line/column.
func ParseQuery(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.ParsedQuery, error) {
	a := pq.Analyze(input.GetQuery())
	out := &gen.ParsedQuery{
		Query: input.GetQuery(),
		Valid: a.Valid,
		Error: toGenError(a.Error),
	}
	if !a.Valid {
		return out, nil
	}
	out.Formatted = a.Formatted
	out.ResultType = toGenResultType(a.ResultType)
	out.MetricNames = a.Metrics
	out.LabelMatchers = toGenMatchers(a.Matchers)
	out.Functions = toGenFunctions(a.Functions)
	out.Aggregations = toGenAggregations(a.Aggregations)
	out.Ranges = toGenRanges(a.Ranges)
	return out, nil
}
