package elasticsearch

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNeedsEsqlTimeFilter(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		timeField string
		want      bool
	}{
		{name: "FROM without WHERE", query: "FROM logs | STATS n = COUNT(*)", timeField: "@timestamp", want: true},
		{name: "TS without WHERE", query: "TS metrics | STATS AVG(cpu) BY host", timeField: "@timestamp", want: true},
		{name: "lowercase source command", query: "from logs | limit 10", timeField: "@timestamp", want: true},
		{name: "WHERE on time field", query: `FROM logs | WHERE @timestamp >= "2026-01-01" | LIMIT 10`, timeField: "@timestamp", want: false},
		{name: "lowercase WHERE on time field", query: "FROM logs | where @timestamp > NOW() - 1 hour", timeField: "@timestamp", want: false},
		{name: "WHERE on time field in a later clause", query: `FROM logs | WHERE level == "error" AND @timestamp > NOW() - 1 day`, timeField: "@timestamp", want: false},
		{name: "WHERE on another field only", query: `FROM logs | WHERE level == "error" | LIMIT 10`, timeField: "@timestamp", want: true},
		{name: "backtick-quoted time field", query: "FROM logs | WHERE `@timestamp` > NOW() - 1 hour", timeField: "@timestamp", want: false},
		{name: "time field is a substring of another name", query: "FROM logs | WHERE @timestamp > NOW() - 1 hour", timeField: "timestamp", want: true},
		{name: "time field is a prefix of another name", query: "FROM logs | WHERE timestamp_ms > 0", timeField: "timestamp", want: true},
		{name: "time field is the last part of a dotted name", query: "FROM logs | WHERE event.timestamp > 0", timeField: "timestamp", want: true},
		{name: "time field matches case-sensitively", query: "FROM logs | WHERE Timestamp > 0", timeField: "timestamp", want: true},
		{name: "time field inside a string literal", query: `FROM logs | WHERE message == "@timestamp"`, timeField: "@timestamp", want: true},
		{name: "time field outside WHERE", query: "FROM logs | SORT @timestamp DESC | KEEP @timestamp", timeField: "@timestamp", want: true},
		{name: "pipe inside a string literal", query: `FROM logs | WHERE message == "a|b" AND @timestamp > NOW() - 1 hour`, timeField: "@timestamp", want: false},
		{name: "leading line and block comments", query: "// errors\n/* last hour */ FROM logs | LIMIT 10", timeField: "@timestamp", want: true},
		{name: "commented-out WHERE on time field", query: "FROM logs\n// | WHERE @timestamp > NOW() - 1 hour\n| LIMIT 10", timeField: "@timestamp", want: true},
		{name: "leading SET command", query: `SET time_zone = "America/New_York"; FROM logs | STATS n = COUNT(*)`, timeField: "@timestamp", want: true},
		{name: "several SET commands", query: `SET unmapped_fields = "nullify"; set time_zone = "UTC";` + "\nFROM logs | LIMIT 10", timeField: "@timestamp", want: true},
		{name: "SET before ROW", query: `SET time_zone = "UTC"; ROW a = 1`, timeField: "@timestamp", want: false},
		{name: "WHERE followed by a parenthesis", query: "FROM logs | WHERE(@timestamp > NOW() - 1 day) | LIMIT 10", timeField: "@timestamp", want: false},
		{name: "ROW source command", query: "ROW a = 1", timeField: "@timestamp", want: false},
		{name: "SHOW source command", query: "SHOW INFO", timeField: "@timestamp", want: false},
		{name: "PROMQL source command", query: "PROMQL rate(http_requests_total[5m])", timeField: "@timestamp", want: false},
		{name: "empty time field", query: "FROM logs | LIMIT 10", timeField: "", want: false},
		{name: "empty query", query: "", timeField: "@timestamp", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, needsEsqlTimeFilter(tt.query, tt.timeField))
		})
	}
}
