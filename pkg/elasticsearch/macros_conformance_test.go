package elasticsearch

import (
	"testing"

	"github.com/grafana/macropro"
	"github.com/grafana/macropro/conformance"
)

func TestMacroConformance(t *testing.T) {
	const golden = "testdata/esql_macros.md"
	suite := conformance.Suite[string]{
		Macros:  esqlMacros,
		Options: esqlOptions,
		Context: macropro.QueryContext[string]{Extra: "logs-*"},
		Cases: []conformance.Case{
			{Query: "FROM $__index"},
			{Query: "FROM $__index()"},
			{Query: "FROM $__index(a)"},
			{Query: "FROM $__index(COALESCE(a, b))"},
			{Query: "FROM $__index | LOOKUP JOIN $__index ON id"},
			{Query: `FROM $__index | WHERE message == "a) -- $__index"`},
			{Query: "FROM $__index // $__index"},
			{Query: "FROM $__index /* $__index */"},
		},
	}
	// update defaults to true in this package, so compare before rewriting.
	conformance.Run(t, suite, golden, false)
	if *update && t.Failed() {
		conformance.Run(t, suite, golden, true)
	}
}
