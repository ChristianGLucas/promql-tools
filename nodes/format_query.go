package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// FormatQuery pretty-prints a PromQL query into its canonical form
// (github.com/prometheus/prometheus/promql/parser's own Prettify) — stable
// whitespace and quoting, semantically identical to the input.
func FormatQuery(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.FormattedQuery, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.FormattedQuery{Valid: a.Valid, Error: toGenError(a.Error), Formatted: a.Formatted}, nil
}
