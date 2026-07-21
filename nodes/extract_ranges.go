package nodes

import (
	"context"

	"christiangeorgelucas/promql-tools/axiom"
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// ExtractRanges returns every range-vector and subquery duration in a
// PromQL query — the `[5m]` in `rate(x[5m])`, or the `[30m:1m]` range+step
// pair in a subquery — as both canonical duration text and seconds.
func ExtractRanges(ctx context.Context, ax axiom.Context, input *gen.PromQLQuery) (*gen.RangeDurations, error) {
	a := pq.Analyze(input.GetQuery())
	return &gen.RangeDurations{Valid: a.Valid, Error: toGenError(a.Error), Ranges: toGenRanges(a.Ranges)}, nil
}
