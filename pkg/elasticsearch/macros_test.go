package elasticsearch

import (
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/stretchr/testify/require"
)

func TestInterpolateEsqlQuery(t *testing.T) {
	tests := []struct {
		name     string
		query    string
		index    string
		expected string
	}{
		{
			name:     "index macro expands to index pattern",
			query:    "FROM $__index | LIMIT 10",
			index:    "logs-*",
			expected: "FROM logs-* | LIMIT 10",
		},
		{
			name:     "index macro expands at every occurrence",
			query:    "FROM $__index | LOOKUP JOIN $__index ON id",
			index:    "logs-*",
			expected: "FROM logs-* | LOOKUP JOIN logs-* ON id",
		},
		{
			name:     "no macros returns query unchanged",
			query:    "FROM logs-* | LIMIT 10",
			index:    "logs-*",
			expected: "FROM logs-* | LIMIT 10",
		},
		{
			name:     "macro names are not matched as substrings of longer names",
			query:    "FROM $__indexes | LIMIT 10",
			index:    "logs-*",
			expected: "FROM $__indexes | LIMIT 10",
		},
		{
			name:     "unknown macros are left untouched",
			query:    "FROM $__index | WHERE ts > $__timeFrom",
			index:    "logs-*",
			expected: "FROM logs-* | WHERE ts > $__timeFrom",
		},
		{
			name:     "index pattern lists expand verbatim",
			query:    "FROM $__index | LIMIT 10",
			index:    "logs-*,metrics-*",
			expected: "FROM logs-*,metrics-* | LIMIT 10",
		},
		{
			name:     "macro names are case sensitive",
			query:    "FROM $__INDEX | LIMIT 10",
			index:    "logs-*",
			expected: "FROM $__INDEX | LIMIT 10",
		},
		{
			name:     "macros inside ES|QL comments still expand",
			query:    "FROM $__index // $__index\n| LIMIT 10",
			index:    "logs-*",
			expected: "FROM logs-* // logs-*\n| LIMIT 10",
		},
		{
			name:     "macros inside ES|QL string literals still expand",
			query:    `FROM $__index | WHERE msg == "$__index"`,
			index:    "logs-*",
			expected: `FROM logs-* | WHERE msg == "logs-*"`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := interpolateEsqlQuery(tt.query, tt.index)
			require.NoError(t, err)
			require.Equal(t, tt.expected, result)
		})
	}
}

func TestInterpolateEsqlTimeVariables(t *testing.T) {
	timeRange := backend.TimeRange{
		From: time.Date(2026, 12, 4, 1, 0, 0, 254_000_000, time.UTC),
		To:   time.Date(2026, 12, 4, 2, 40, 0, 254_000_000, time.FixedZone("UTC+1", 3600)),
	}

	tests := []struct {
		name     string
		query    string
		expected string
	}{
		{
			name:     "iso format inside string literals",
			query:    `FROM logs | WHERE @timestamp >= "${__from:date:iso}" AND @timestamp <= "${__to:date:iso}"`,
			expected: `FROM logs | WHERE @timestamp >= "2026-12-04T01:00:00.254Z" AND @timestamp <= "2026-12-04T01:40:00.254Z"`,
		},
		{
			name:     "date format defaults to iso",
			query:    `FROM logs | WHERE @timestamp >= "${__from:date}"`,
			expected: `FROM logs | WHERE @timestamp >= "2026-12-04T01:00:00.254Z"`,
		},
		{
			name:     "plain variables are epoch milliseconds",
			query:    "FROM logs | WHERE @timestamp >= TO_DATETIME(${__from}) AND @timestamp <= TO_DATETIME($__to)",
			expected: "FROM logs | WHERE @timestamp >= TO_DATETIME(1796346000254) AND @timestamp <= TO_DATETIME(1796348400254)",
		},
		{
			name:     "seconds format",
			query:    "FROM logs | EVAL from = ${__from:date:seconds}, to = ${__to:date:seconds}",
			expected: "FROM logs | EVAL from = 1796346000, to = 1796348400",
		},
		{
			name:     "custom date formats are left untouched",
			query:    `FROM logs | WHERE day == "${__from:date:YYYY-MM-DD}"`,
			expected: `FROM logs | WHERE day == "${__from:date:YYYY-MM-DD}"`,
		},
		{
			name:     "longer names are left untouched",
			query:    "FROM logs | EVAL a = $__fromX, b = $__to_date, c = $__timeFrom",
			expected: "FROM logs | EVAL a = $__fromX, b = $__to_date, c = $__timeFrom",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.expected, interpolateEsqlTimeVariables(tt.query, timeRange))
		})
	}
}
