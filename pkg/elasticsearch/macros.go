package elasticsearch

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/macropro"
)

// esqlMacros are the macros supported in ES|QL queries. The QueryContext
// Extra field carries the resolved index pattern for $__index.
var esqlMacros = macropro.MacroMap[string]{
	"index": func(ctx macropro.QueryContext[string], _ []string) (string, error) {
		return ctx.Extra, nil
	},
}

var esqlOptions = []macropro.Option{macropro.WithComments(0)}

// interpolateEsqlQuery expands macros in an ES|QL query. Comment stripping is
// disabled to keep the query text intact: ES|QL uses // and /* */ comments
// rather than SQL's --, and Elasticsearch handles them itself.
func interpolateEsqlQuery(query string, index string) (string, error) {
	return macropro.Interpolate(query, esqlMacros, macropro.QueryContext[string]{
		Extra: index,
	}, esqlOptions...)
}

var esqlTimeVariable = regexp.MustCompile(`\$__(?:from|to)\b|\$\{__(?:from|to)(?::date(?::iso|:seconds)?)?\}`)

// interpolateEsqlTimeVariables resolves $__from and $__to to the request time range, except in custom date formats.
func interpolateEsqlTimeVariables(query string, timeRange backend.TimeRange) string {
	return esqlTimeVariable.ReplaceAllStringFunc(query, func(variable string) string {
		name, format, _ := strings.Cut(strings.Trim(variable, "${}"), ":")
		t := timeRange.From
		if name == "__to" {
			t = timeRange.To
		}
		switch format {
		case "":
			return strconv.FormatInt(t.UnixMilli(), 10)
		case "date:seconds":
			return strconv.FormatInt(t.Unix(), 10)
		default:
			return t.UTC().Format("2006-01-02T15:04:05.000Z")
		}
	})
}
