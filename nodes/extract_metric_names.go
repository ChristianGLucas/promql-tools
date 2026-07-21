package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractMetricNames returns every metric name referenced in a PromQL
// query — both `metric_name{...}` selectors and an explicit
// `{__name__="metric_name"}` matcher — deduplicated, in first-occurrence
// order.
func ExtractMetricNames(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.MetricNames, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.MetricNames{Valid: a.Valid, Error: toGenError(a.Error), Names: a.Metrics}, nil
}
