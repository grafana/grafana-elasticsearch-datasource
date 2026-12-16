package client

import (
	"flag"
	"testing"

	"github.com/grafana/macropro/conformance"
)

var update = flag.Bool("update", false, "rewrite golden files")

func TestMacroConformance(t *testing.T) {
	conformance.Run(t, conformance.Suite[struct{}]{
		Macros:  searchBodyMacros,
		Options: searchBodyOptions,
		Cases: []conformance.Case{
			{Query: "$__interval"},
			{Query: "$__interval()"},
			{Query: `{"fixed_interval":"$__interval"}`},
			{Query: "$__interval_ms"},
			{Query: "$__interval_ms()"},
			{Query: `{"interval":$__interval_ms}`},
			{Query: "Math.max($__interval_ms, doc['a'].value)"},
			{Query: "$__interval_ms(COALESCE(a, b))"},
			{Query: "$__interval_msms"},
			{Query: "$__interval_msms()"},
			{Query: `{"fixed_interval":"$__interval_msms"}`},
			{Query: `{"query":"a -- $__interval_ms /* $__interval */"}`},
		},
	}, "testdata/search_body_macros.md", *update)
}
