# promql-tools

Composable Axiom nodes for deterministic, offline parsing, structural
analysis, and inspection of **PromQL** (Prometheus Query Language) query
strings AND **Prometheus rule files** (the YAML behind `rule_files:` —
alerting + recording rule groups), published as
`christiangeorgelucas/promql-tools`.

Built for the Axiom marketplace. Fifteen stateless nodes cover the query
side and the rule-file side of what an observability/SRE agent works with
constantly: dashboards, SLOs, alert refactoring, runbook automation.

## Use it from your agent or app

Every node in this package is a **live, auto-scaling API endpoint** on the
[Axiom](https://axiomide.com) marketplace — call it from an AI agent or your own
code, with nothing to self-host.

**📦 See it on the marketplace:**
https://dev.axiomide.com/marketplace/christiangeorgelucas/promql-tools@0.1.1

**Hook it up to an AI agent (MCP).** Add Axiom's hosted MCP server to any MCP
client and every node becomes a typed tool your agent can call — search the
catalog, inspect a schema, and invoke it directly.

```bash
# Claude Code
claude mcp add --transport http axiom https://api.axiomide.com/mcp \
  --header "Authorization: Bearer $AXIOM_API_KEY"
```

Claude Desktop, Cursor, or any config-based client:

```json
{
  "mcpServers": {
    "axiom": {
      "type": "http",
      "url": "https://api.axiomide.com/mcp",
      "headers": { "Authorization": "Bearer YOUR_AXIOM_API_KEY" }
    }
  }
}
```

**Call it from the CLI.**

```bash
axiom invoke christiangeorgelucas/promql-tools/ParseQuery --input '{ ... }'
```

**Call it over HTTP.**

```bash
curl -X POST https://api.axiomide.com/invocations/v1/nodes/christiangeorgelucas/promql-tools/0.1.1/ParseQuery \
  -H "Authorization: Bearer $AXIOM_API_KEY" \
  -H 'Content-Type: application/json' \
  -d '{ ... }'
```

> Input/output schema for each node is on the marketplace page above, or via
> `axiom inspect node christiangeorgelucas/promql-tools/ParseQuery`.

### Get started free

Install the CLI:

```bash
# macOS / Linux — Homebrew
brew install axiomide/tap/axiom

# macOS / Linux — install script
curl -fsSL https://raw.githubusercontent.com/AxiomIDE/axiom-releases/main/install.sh | sh
```

**Windows:** download the `windows/amd64` `.zip` from the
[releases page](https://github.com/AxiomIDE/axiom-releases/releases), unzip it,
and put `axiom.exe` on your `PATH`.

Then `axiom version` to verify, `axiom login` (GitHub or Google) to authenticate,
and create an API key under **Console → API Keys**. Docs and sign-up at
**[axiomide.com](https://axiomide.com)**.

## Why this shape

PromQL parsing wraps
[`github.com/prometheus/prometheus/promql/parser`](https://pkg.go.dev/github.com/prometheus/prometheus/promql/parser)
(Apache-2.0) — the actual parser Prometheus itself ships, not a port or a
community re-implementation. It produces a fully typed AST, a canonical
pretty-printer (`Prettify`), and 1-based line/column parse-error positions
out of the box.

Rule-file YAML is decoded with
[`go.yaml.in/yaml/v3`](https://pkg.go.dev/go.yaml.in/yaml/v3) (MIT, the
official continuation of `gopkg.in/yaml.v3`) using `KnownFields(true)` —
unknown top-level keys are rejected rather than silently ignored — with a
built-in guard against alias-expansion ("billion laughs") bombs. Every
`expr:` found in a rule file is itself re-parsed with the same PromQL
parser, so rule-file analysis and query analysis share one source of truth
for "is this expression valid."

Every node is a pure, single-input -> single-output transform. Query/rule
text is always caller-supplied — no Prometheus server access, no network
call, no wall-clock read, no randomness anywhere in this package.

## Nodes

**Query analysis** (input: `PromQLQuery{query}`)

| Node | Output |
|---|---|
| `ParseQuery` | Full structural analysis in one call: validity, canonical pretty-print, result type, metric names, label matchers, functions, aggregations, ranges |
| `ValidateQuery` | Syntactic validity only, with 1-based line/column on failure |
| `ExtractMetricNames` | Every metric name referenced (literal selector or explicit `__name__` matcher), deduplicated |
| `ExtractLabelMatchers` | Every label matcher (`=`, `!=`, `=~`, `!~`) across every selector, tagged with its metric context |
| `ExtractFunctions` | Every function call (`rate`, `histogram_quantile`, ...) with argument count |
| `ExtractAggregations` | Every aggregation (`sum`, `topk`, ...) with its `by`/`without` grouping |
| `ExtractRanges` | Every range-vector/subquery duration (`[5m]`, `[30m:1m]`) as text and seconds |
| `FormatQuery` | Canonical pretty-printed form |
| `DetectResultType` | Instant vector / range vector / scalar / string |

**Rule-file analysis** (input: `RuleFile{yaml}`)

| Node | Output |
|---|---|
| `ParseRuleFile` | Full groups -> rules structure; a bad `expr` or missing field is reported per-rule without dropping the rest of the file |
| `ListAlertingRules` | Every `alert:` rule — name, expr, for, keep_firing_for, labels, annotations |
| `ListRecordingRules` | Every `record:` rule — name, expr, labels |
| `ExtractRuleExpressions` | Every rule's `expr`, tagged with group/name/kind, ready to feed into the query nodes above |
| `ExtractRuleFileInventory` | The union of every metric name and label matcher referenced anywhere in the file, deduplicated and sorted — a dependency/coverage audit |
| `ValidateRuleFile` | Every structural problem in the file (bad group/rule shape, invalid durations, bad label names), not just the first |

## Error handling

Malformed input — an invalid PromQL query, unparseable rule-file YAML, or a
rule file that doesn't match the Prometheus rule-file schema — always
returns a structured error (with line/column position, where available),
never a crash.

## License

MIT.
