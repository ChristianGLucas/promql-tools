package nodes_test

import (
	"context"
	"testing"

	gen "christiangeorgelucas/promql-tools/gen"
	"christiangeorgelucas/promql-tools/nodes"
)

func TestExtractLabelMatchers_AllFourOperators(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	q := `up{job="a", instance!="b", env=~"prod.*", region!~"eu-.*"}`
	got, err := nodes.ExtractLabelMatchers(ctx, ax, &gen.PromQLQuery{Query: q})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Matchers) != 4 {
		t.Fatalf("Matchers = %+v, want 4 entries", got.Matchers)
	}
	byLabel := map[string]*gen.LabelMatcher{}
	for _, m := range got.Matchers {
		byLabel[m.Label] = m
		if m.MetricContext != "up" {
			t.Errorf("matcher %q has MetricContext=%q, want %q", m.Label, m.MetricContext, "up")
		}
	}
	want := map[string]struct{ op, value string }{
		"job":      {"=", "a"},
		"instance": {"!=", "b"},
		"env":      {"=~", "prod.*"},
		"region":   {"!~", "eu-.*"},
	}
	for label, w := range want {
		m, ok := byLabel[label]
		if !ok {
			t.Errorf("missing matcher for label %q", label)
			continue
		}
		if m.Op != w.op || m.Value != w.value {
			t.Errorf("matcher %q = {op:%q value:%q}, want {op:%q value:%q}", label, m.Op, m.Value, w.op, w.value)
		}
	}
	// The literal metric name "up" must not also show up as a __name__ matcher.
	if _, ok := byLabel["__name__"]; ok {
		t.Error("synthetic __name__ matcher leaked into LabelMatchers; ExtractMetricNames already covers it")
	}
}

func TestExtractLabelMatchers_ExplicitNameRegexIsKept(t *testing.T) {
	ctx := context.Background()
	ax := newTestContext(t)

	// A regex __name__ matcher is a genuine, non-synthetic matcher and must
	// be reported (unlike an exact-match __name__, which duplicates
	// ExtractMetricNames and is filtered).
	got, err := nodes.ExtractLabelMatchers(ctx, ax, &gen.PromQLQuery{Query: `{__name__=~"job:.*"}`})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !got.Valid {
		t.Fatalf("expected valid=true, got error: %v", got.Error)
	}
	if len(got.Matchers) != 1 || got.Matchers[0].Label != "__name__" || got.Matchers[0].Op != "=~" {
		t.Errorf("Matchers = %+v, want a single __name__=~ matcher", got.Matchers)
	}
}
