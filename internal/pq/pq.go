// Package pq is the internal helper layer shared by every node in
// christiangeorgelucas/promql-tools. It owns the one-time work of driving
// github.com/prometheus/prometheus/promql/parser — parsing a query string
// into its AST, walking that AST into the flat views each node exposes, and
// converting the parser's own error type into our own position-carrying
// ParseError. Nodes call Analyze once and read the subset of fields they
// need; none of them touch the parser package directly.
package pq

import (
	"errors"
	"fmt"
	"time"

	"github.com/prometheus/common/model"
	"github.com/prometheus/prometheus/model/labels"
	"github.com/prometheus/prometheus/promql/parser"
)

// MaxInputBytes bounds every text input this package accepts (a raw PromQL
// query string, or a raw rule-file YAML document), checked before parsing
// begins. It is generous for any real query or rule file while keeping
// parse cost (and, transitively, AST depth — the parser and our own
// AST-walk are both driven directly by input length for the pathological
// "many nested parens" case) bounded.
const MaxInputBytes = 256 * 1024

// ParseError is the internal, parser-agnostic error shape every node
// converts into its gen.ParseError output field.
type ParseError struct {
	Message string
	Code    string
	Line    int
	Column  int
}

const (
	CodeInvalidSyntax    = "INVALID_SYNTAX"
	CodeTooLarge         = "TOO_LARGE"
	CodeInvalidStructure = "INVALID_STRUCTURE"
)

// TooLarge builds the structured error for an oversized input.
func TooLarge(what string) *ParseError {
	return &ParseError{
		Code:    CodeTooLarge,
		Message: fmt.Sprintf("%s is %s; the limit is %d bytes", what, "too large", MaxInputBytes),
	}
}

// CheckSize returns a TooLarge ParseError iff the input exceeds MaxInputBytes.
func CheckSize(what string, input []byte) *ParseError {
	if len(input) > MaxInputBytes {
		return TooLarge(what)
	}
	return nil
}

// lineCol converts a zero-based byte offset within text into a 1-based
// (line, column) pair, matching the convention used throughout Prometheus's
// own posrange.PositionRange.StartPosInput.
func lineCol(text string, pos int) (int, int) {
	if pos < 0 || pos > len(text) {
		return 0, 0
	}
	line := 1
	lastBreak := -1
	for i, c := range text[:pos] {
		if c == '\n' {
			lastBreak = i
			line++
		}
	}
	return line, pos - lastBreak
}

// errorFromParse converts the error returned by parser.Parser.ParseExpr into
// our ParseError, extracting the first reported position when available.
func errorFromParse(query string, err error) *ParseError {
	if err == nil {
		return nil
	}
	var perrs parser.ParseErrors
	if errors.As(err, &perrs) && len(perrs) > 0 {
		pe := perrs[0]
		line, col := lineCol(query, int(pe.PositionRange.Start))
		return &ParseError{
			Code:    CodeInvalidSyntax,
			Message: pe.Err.Error(),
			Line:    line,
			Column:  col,
		}
	}
	return &ParseError{Code: CodeInvalidSyntax, Message: err.Error()}
}

// LabelMatcher is the flat view of one label matcher, tagged with the
// metric name of the vector selector it was found in (if any).
type LabelMatcher struct {
	Label         string
	Op            string
	Value         string
	MetricContext string
}

type FunctionCall struct {
	Name     string
	ArgCount int
}

type Aggregation struct {
	Op             string
	GroupingLabels []string
	Without        bool
	HasGrouping    bool
}

type RangeDuration struct {
	Duration        string
	DurationSeconds float64
	IsSubquery      bool
	Step            string
}

// Analysis is the full structural breakdown of one PromQL query, built once
// by Analyze and read piecemeal by every query-side node.
type Analysis struct {
	Valid        bool
	Error        *ParseError
	Formatted    string
	ResultType   string // "instant_vector" | "range_vector" | "scalar" | "string"
	Metrics      []string
	Matchers     []LabelMatcher
	Functions    []FunctionCall
	Aggregations []Aggregation
	Ranges       []RangeDuration
}

func resultTypeString(t parser.ValueType) string {
	switch t {
	case parser.ValueTypeVector:
		return "instant_vector"
	case parser.ValueTypeMatrix:
		return "range_vector"
	case parser.ValueTypeScalar:
		return "scalar"
	case parser.ValueTypeString:
		return "string"
	default:
		return ""
	}
}

// Analyze parses query and, on success, walks the resulting AST exactly
// once to populate every field of Analysis. On a parse failure, only Valid
// and Error are meaningful.
func Analyze(query string) *Analysis {
	if e := CheckSize("query", []byte(query)); e != nil {
		return &Analysis{Valid: false, Error: e}
	}
	expr, err := parser.ParseExpr(query)
	if err != nil {
		return &Analysis{Valid: false, Error: errorFromParse(query, err)}
	}

	a := &Analysis{
		Valid:      true,
		Formatted:  parser.Prettify(expr),
		ResultType: resultTypeString(expr.Type()),
	}

	metricSet := map[string]struct{}{}
	var metrics []string
	addMetric := func(name string) {
		if name == "" {
			return
		}
		if _, ok := metricSet[name]; !ok {
			metricSet[name] = struct{}{}
			metrics = append(metrics, name)
		}
	}

	parser.Inspect(expr, func(node parser.Node, _ []parser.Node) error {
		switch n := node.(type) {
		case *parser.VectorSelector:
			addMetric(n.Name)
			for _, m := range n.LabelMatchers {
				if m.Name == labels.MetricName {
					if m.Type == labels.MatchEqual {
						addMetric(m.Value)
						continue // synthetic or explicit literal __name__==X; already captured as a metric
					}
				}
				a.Matchers = append(a.Matchers, LabelMatcher{
					Label:         m.Name,
					Op:            m.Type.String(),
					Value:         m.Value,
					MetricContext: n.Name,
				})
			}
		case *parser.Call:
			name := ""
			if n.Func != nil {
				name = n.Func.Name
			}
			a.Functions = append(a.Functions, FunctionCall{Name: name, ArgCount: len(n.Args)})
		case *parser.AggregateExpr:
			a.Aggregations = append(a.Aggregations, Aggregation{
				Op:             n.Op.String(),
				GroupingLabels: append([]string(nil), n.Grouping...),
				Without:        n.Without,
				HasGrouping:    n.Grouping != nil,
			})
		case *parser.MatrixSelector:
			a.Ranges = append(a.Ranges, RangeDuration{
				Duration:        model.Duration(n.Range).String(),
				DurationSeconds: n.Range.Seconds(),
				IsSubquery:      false,
			})
		case *parser.SubqueryExpr:
			step := ""
			if n.Step > 0 {
				step = model.Duration(n.Step).String()
			}
			a.Ranges = append(a.Ranges, RangeDuration{
				Duration:        model.Duration(n.Range).String(),
				DurationSeconds: n.Range.Seconds(),
				IsSubquery:      true,
				Step:            step,
			})
		}
		return nil
	})

	a.Metrics = metrics
	return a
}

// ValidateExpr parses query and reports only whether it is valid, cheaper
// than Analyze when the caller does not need the full breakdown.
func ValidateExpr(query string) (bool, *ParseError) {
	if e := CheckSize("query", []byte(query)); e != nil {
		return false, e
	}
	_, err := parser.ParseExpr(query)
	if err != nil {
		return false, errorFromParse(query, err)
	}
	return true, nil
}

// ParseDurationText validates a Prometheus duration literal (as used in
// `for:`, `keep_firing_for:`, and `interval:` rule-file fields) and returns
// it as a time.Duration. Empty input parses to 0 with no error (callers
// treat 0 as "unset").
func ParseDurationText(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	d, err := model.ParseDuration(s)
	if err != nil {
		return 0, err
	}
	return time.Duration(d), nil
}
