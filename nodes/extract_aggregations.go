package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractAggregations returns every aggregation expression in a PromQL
// query (sum, avg, topk, count_values, ...) with its by/without grouping
// labels. has_grouping distinguishes "no by/without clause at all" from an
// explicit, empty `by ()`.
func ExtractAggregations(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.Aggregations, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.Aggregations{Valid: a.Valid, Error: toGenError(a.Error), Aggregations: toGenAggregations(a.Aggregations)}, nil
}
