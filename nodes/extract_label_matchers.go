package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractLabelMatchers returns every label matcher used across every vector
// selector in a PromQL query — label name, operator (=, !=, =~, !~), value,
// and the metric name of the selector it came from. A matcher that merely
// spells out the selector's own literal metric name (the implicit
// `__name__="x"` behind `x{...}`) is not repeated here — see
// ExtractMetricNames for that.
func ExtractLabelMatchers(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.LabelMatchers, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.LabelMatchers{Valid: a.Valid, Error: toGenError(a.Error), Matchers: toGenMatchers(a.Matchers)}, nil
}
