package nodes

import (
	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/internal/pq"
)

// convert.go centralizes every internal-pq-type -> gen-message conversion so
// each node file stays a thin call into internal/pq plus a field mapping.

func toGenError(e *pq.ParseError) *gen.ParseError {
	if e == nil {
		return nil
	}
	return &gen.ParseError{
		Message: e.Message,
		Code:    e.Code,
		Line:    int32(e.Line),
		Column:  int32(e.Column),
	}
}

func toGenMatcher(m pq.LabelMatcher) *gen.LabelMatcher {
	return &gen.LabelMatcher{
		Label:         m.Label,
		Op:            m.Op,
		Value:         m.Value,
		MetricContext: m.MetricContext,
	}
}

func toGenMatchers(ms []pq.LabelMatcher) []*gen.LabelMatcher {
	out := make([]*gen.LabelMatcher, 0, len(ms))
	for _, m := range ms {
		out = append(out, toGenMatcher(m))
	}
	return out
}

func toGenFunction(f pq.FunctionCall) *gen.FunctionCall {
	return &gen.FunctionCall{Name: f.Name, ArgCount: int32(f.ArgCount)}
}

func toGenFunctions(fs []pq.FunctionCall) []*gen.FunctionCall {
	out := make([]*gen.FunctionCall, 0, len(fs))
	for _, f := range fs {
		out = append(out, toGenFunction(f))
	}
	return out
}

func toGenAggregation(a pq.Aggregation) *gen.Aggregation {
	return &gen.Aggregation{
		Op:             a.Op,
		GroupingLabels: append([]string(nil), a.GroupingLabels...),
		Without:        a.Without,
		HasGrouping:    a.HasGrouping,
	}
}

func toGenAggregations(as []pq.Aggregation) []*gen.Aggregation {
	out := make([]*gen.Aggregation, 0, len(as))
	for _, a := range as {
		out = append(out, toGenAggregation(a))
	}
	return out
}

func toGenRange(r pq.RangeDuration) *gen.RangeDuration {
	return &gen.RangeDuration{
		Duration:        r.Duration,
		DurationSeconds: r.DurationSeconds,
		IsSubquery:      r.IsSubquery,
		Step:            r.Step,
	}
}

func toGenRanges(rs []pq.RangeDuration) []*gen.RangeDuration {
	out := make([]*gen.RangeDuration, 0, len(rs))
	for _, r := range rs {
		out = append(out, toGenRange(r))
	}
	return out
}

func toGenResultType(s string) gen.ResultType {
	switch s {
	case "instant_vector":
		return gen.ResultType_INSTANT_VECTOR
	case "range_vector":
		return gen.ResultType_RANGE_VECTOR
	case "scalar":
		return gen.ResultType_SCALAR
	case "string":
		return gen.ResultType_STRING
	default:
		return gen.ResultType_RESULT_TYPE_UNKNOWN
	}
}

func toGenRule(r pq.Rule) *gen.Rule {
	return &gen.Rule{
		Alert:         r.Alert,
		Record:        r.Record,
		Expr:          r.Expr,
		ForDuration:   r.ForDuration,
		KeepFiringFor: r.KeepFiringFor,
		Labels:        r.Labels,
		Annotations:   r.Annotations,
		IsAlerting:    r.IsAlerting,
	}
}

func toGenGroup(g pq.RuleGroup) *gen.RuleGroup {
	rules := make([]*gen.Rule, 0, len(g.Rules))
	for _, r := range g.Rules {
		rules = append(rules, toGenRule(r))
	}
	return &gen.RuleGroup{Name: g.Name, Interval: g.Interval, Rules: rules}
}

func toGenGroups(gs []pq.RuleGroup) []*gen.RuleGroup {
	out := make([]*gen.RuleGroup, 0, len(gs))
	for _, g := range gs {
		out = append(out, toGenGroup(g))
	}
	return out
}

func toGenErrors(es []*pq.ParseError) []*gen.ParseError {
	out := make([]*gen.ParseError, 0, len(es))
	for _, e := range es {
		out = append(out, toGenError(e))
	}
	return out
}
