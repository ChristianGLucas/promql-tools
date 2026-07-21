package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ValidateQuery reports only whether a PromQL query is syntactically
// well-formed, with the parse error's 1-based line/column when it is not.
// Cheaper than ParseQuery when the caller does not need the full AST
// breakdown.
func ValidateQuery(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.ValidationResult, error) {
	valid, err := pq.ValidateExpr(input.GetQuery())
	return &gen.ValidationResult{Valid: valid, Error: toGenError(err)}, nil
}
