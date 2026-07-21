package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// DetectResultType infers a PromQL query's result type — instant vector,
// range vector, scalar, or string — from its parsed AST.
func DetectResultType(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.ResultTypeInfo, error) {
	a := pq.Analyze(input.GetQuery())
	out := &gen.ResultTypeInfo{Valid: a.Valid, Error: toGenError(a.Error)}
	if a.Valid {
		out.ResultType = toGenResultType(a.ResultType)
		out.TypeString = a.ResultType
	}
	return out, nil
}
