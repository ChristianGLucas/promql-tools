package pq

import (
	"fmt"
	"regexp"
	"strings"

	"go.yaml.in/yaml/v3"
)

// MaxRuleCount bounds the total number of rules (summed across every group)
// a rule file may contain before ParseRuleFile refuses to walk it further.
const MaxRuleCount = 2000

// recordNamePattern / labelNamePattern are Prometheus's classic (legacy)
// metric/label name grammars. They are intentionally not exhaustive of every
// UTF-8 naming-scheme nuance Prometheus itself now supports — this package
// flags the common, unambiguous mistakes (a blank name, a name with spaces,
// a label literally named "__name__") rather than fully reimplementing
// Prometheus's naming-scheme negotiation.
var (
	recordNamePattern = regexp.MustCompile(`^[a-zA-Z_:][a-zA-Z0-9_:]*$`)
	labelNamePattern  = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)
)

// Rule is the internal, flat view of one alerting or recording rule.
type Rule struct {
	Alert         string
	Record        string
	Expr          string
	ForDuration   string
	KeepFiringFor string
	Labels        map[string]string
	Annotations   map[string]string
	IsAlerting    bool
}

// RuleGroup is one `groups:` entry.
type RuleGroup struct {
	Name     string
	Interval string
	Rules    []Rule
}

// RuleFileResult is the full outcome of parsing one rule file.
type RuleFileResult struct {
	Valid      bool
	Error      *ParseError // fatal: the file did not decode at all
	Groups     []RuleGroup
	RuleErrors []*ParseError // non-fatal: a structural problem in one rule/group
}

// yaml decode targets — deliberately plain strings/maps (not model.Duration
// or yaml.Node) so that one malformed field never aborts decoding the whole
// document; every semantic check runs afterward, per rule, as a recoverable
// diagnostic collected into RuleFileResult.RuleErrors instead.
type yamlRuleFile struct {
	Groups []yamlGroup `yaml:"groups"`
}

type yamlGroup struct {
	Name     string     `yaml:"name"`
	Interval string     `yaml:"interval"`
	Rules    []yamlRule `yaml:"rules"`
}

type yamlRule struct {
	Record        string            `yaml:"record"`
	Alert         string            `yaml:"alert"`
	Expr          string            `yaml:"expr"`
	For           string            `yaml:"for"`
	KeepFiringFor string            `yaml:"keep_firing_for"`
	Labels        map[string]string `yaml:"labels"`
	Annotations   map[string]string `yaml:"annotations"`
}

func structuralError(format string, args ...any) *ParseError {
	return &ParseError{Code: CodeInvalidStructure, Message: fmt.Sprintf(format, args...)}
}

// ParseRuleFile decodes and validates a Prometheus rule file. It always
// returns every group/rule it could decode, even when some rules carry a
// structural problem — callers that need a hard pass/fail should check
// Valid (decode-level) and len(RuleErrors) (rule-level) together.
func ParseRuleFile(text string) *RuleFileResult {
	if e := CheckSize("rule file", []byte(text)); e != nil {
		return &RuleFileResult{Valid: false, Error: e}
	}

	dec := yaml.NewDecoder(strings.NewReader(text))
	dec.KnownFields(true)
	var doc yamlRuleFile
	if err := dec.Decode(&doc); err != nil {
		return &RuleFileResult{Valid: false, Error: classifyYAMLError(err)}
	}

	// A second YAML document (`---` separator) is not part of the
	// Prometheus rule-file format; only the first is processed. Detect and
	// note it does not error — matches upstream rulefmt's own behavior of
	// warning, not failing.
	var second any
	_ = dec.Decode(&second)

	if doc.Groups == nil {
		return &RuleFileResult{Valid: false, Error: structuralError("rule file has no top-level 'groups' key")}
	}

	totalRules := 0
	for _, g := range doc.Groups {
		totalRules += len(g.Rules)
	}
	if totalRules > MaxRuleCount {
		return &RuleFileResult{Valid: false, Error: &ParseError{
			Code:    CodeTooLarge,
			Message: fmt.Sprintf("rule file has %d rules; the limit is %d", totalRules, MaxRuleCount),
		}}
	}

	result := &RuleFileResult{Valid: true}
	seenGroupNames := map[string]bool{}

	for _, g := range doc.Groups {
		if g.Name == "" {
			result.RuleErrors = append(result.RuleErrors, structuralError("a group has no 'name'"))
		} else if seenGroupNames[g.Name] {
			result.RuleErrors = append(result.RuleErrors, structuralError("duplicate group name %q", g.Name))
		}
		seenGroupNames[g.Name] = true

		if g.Interval != "" {
			if _, err := ParseDurationText(g.Interval); err != nil {
				result.RuleErrors = append(result.RuleErrors, structuralError(
					"group %q: invalid interval %q: %v", g.Name, g.Interval, err))
			}
		}

		group := RuleGroup{Name: g.Name, Interval: g.Interval}

		for i, r := range g.Rules {
			rule, errs := validateRule(g.Name, i, r)
			result.RuleErrors = append(result.RuleErrors, errs...)
			group.Rules = append(group.Rules, rule)
		}

		result.Groups = append(result.Groups, group)
	}

	return result
}

func validateRule(groupName string, index int, r yamlRule) (Rule, []*ParseError) {
	var errs []*ParseError
	ruleLabel := func() string {
		name := r.Alert
		if name == "" {
			name = r.Record
		}
		if name == "" {
			return fmt.Sprintf("group %q, rule %d", groupName, index)
		}
		return fmt.Sprintf("group %q, rule %d (%q)", groupName, index, name)
	}

	rule := Rule{
		Alert:         r.Alert,
		Record:        r.Record,
		Expr:          r.Expr,
		ForDuration:   r.For,
		KeepFiringFor: r.KeepFiringFor,
		Labels:        r.Labels,
		Annotations:   r.Annotations,
		IsAlerting:    r.Alert != "",
	}

	switch {
	case r.Alert != "" && r.Record != "":
		errs = append(errs, structuralError("%s: only one of 'alert' and 'record' may be set", ruleLabel()))
	case r.Alert == "" && r.Record == "":
		errs = append(errs, structuralError("%s: exactly one of 'alert' or 'record' must be set", ruleLabel()))
	case r.Record != "":
		if !recordNamePattern.MatchString(r.Record) {
			errs = append(errs, structuralError("%s: %q is not a valid recording-rule (metric) name", ruleLabel(), r.Record))
		}
		if r.For != "" {
			errs = append(errs, structuralError("%s: recording rules may not set 'for'", ruleLabel()))
		}
		if r.KeepFiringFor != "" {
			errs = append(errs, structuralError("%s: recording rules may not set 'keep_firing_for'", ruleLabel()))
		}
		if len(r.Annotations) > 0 {
			errs = append(errs, structuralError("%s: recording rules may not set 'annotations'", ruleLabel()))
		}
	}

	if r.Expr == "" {
		errs = append(errs, structuralError("%s: 'expr' is required", ruleLabel()))
	} else {
		if valid, perr := ValidateExpr(r.Expr); !valid {
			errs = append(errs, structuralError("%s: invalid PromQL in 'expr': %s", ruleLabel(), perr.Message))
		}
	}

	if r.For != "" {
		if _, err := ParseDurationText(r.For); err != nil {
			errs = append(errs, structuralError("%s: invalid 'for' duration %q: %v", ruleLabel(), r.For, err))
		}
	}
	if r.KeepFiringFor != "" {
		if _, err := ParseDurationText(r.KeepFiringFor); err != nil {
			errs = append(errs, structuralError("%s: invalid 'keep_firing_for' duration %q: %v", ruleLabel(), r.KeepFiringFor, err))
		}
	}

	for name := range r.Labels {
		if name == "__name__" {
			errs = append(errs, structuralError("%s: labels may not set '__name__'", ruleLabel()))
		} else if !labelNamePattern.MatchString(name) {
			errs = append(errs, structuralError("%s: %q is not a valid label name", ruleLabel(), name))
		}
	}

	return rule, errs
}

// classifyYAMLError distinguishes an unknown-field (structural) decode
// failure from a plain YAML syntax error, so ParseError.Code is meaningful.
func classifyYAMLError(err error) *ParseError {
	msg := err.Error()
	if strings.Contains(msg, "not found in type") || strings.Contains(msg, "already set in map") {
		return &ParseError{Code: CodeInvalidStructure, Message: msg}
	}
	return &ParseError{Code: CodeInvalidSyntax, Message: msg}
}
