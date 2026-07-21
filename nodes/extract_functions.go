package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractFunctions returns every function call in a PromQL query (rate,
// sum, histogram_quantile, etc.) with each call's argument count, in the
// order they appear.
func ExtractFunctions(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.FunctionCalls, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.FunctionCalls{Valid: a.Valid, Error: toGenError(a.Error), Functions: toGenFunctions(a.Functions)}, nil
}
