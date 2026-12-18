package elasticsearch

import (
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/data"
	"github.com/stretchr/testify/require"

	es "github.com/grafana/grafana-elasticsearch-datasource/pkg/elasticsearch/client"
)

func TestFindTheFirstNonNilDocValueForPropName(t *testing.T) {
	t.Run("returns nil for empty docs without panicking", func(t *testing.T) {
		require.NotPanics(t, func() {
			require.Nil(t, findTheFirstNonNilDocValueForPropName(nil, "field"))
			require.Nil(t, findTheFirstNonNilDocValueForPropName([]map[string]interface{}{}, "field"))
		})
	})

	t.Run("returns the first non-nil value", func(t *testing.T) {
		docs := []map[string]interface{}{
			{"field": nil},
			{"field": "value"},
		}
		require.Equal(t, "value", findTheFirstNonNilDocValueForPropName(docs, "field"))
	})

	t.Run("falls back to the first doc's value when all are nil", func(t *testing.T) {
		docs := []map[string]interface{}{{"field": nil}}
		require.Nil(t, findTheFirstNonNilDocValueForPropName(docs, "field"))
	})
}

func TestCreatePropKeys(t *testing.T) {
	t.Run("returns keys sorted alphabetically", func(t *testing.T) {
		props := map[string]string{"zeta": "1", "alpha": "2", "mike": "3"}
		require.Equal(t, []string{"alpha", "mike", "zeta"}, createPropKeys(props))
	})

	t.Run("returns an empty slice for an empty map", func(t *testing.T) {
		require.Empty(t, createPropKeys(map[string]string{}))
	})
}

func TestProcessDocsToDataFrameFields_ArrayValues(t *testing.T) {
	jsonType, str := data.FieldTypeJSON.NullableType(), data.FieldTypeNullableString
	tests := []struct {
		name       string
		legacyLogs bool
		host       []any
		message    []any
		want       []data.FieldType
	}{
		{"scalar first, array later", false, []any{"a", []any{"b", "c"}}, []any{"x", "y"}, []data.FieldType{jsonType, str}},
		{"array first", false, []any{[]any{"b", "c"}, "a"}, []any{"x", nil}, []data.FieldType{jsonType, str}},
		{"raw data has no body", false, []any{"a", []any{"b", "c"}}, []any{"x", []any{"y", "z"}}, []data.FieldType{jsonType, jsonType}},
		{"legacy logs keep the first string field", true, []any{"a", []any{"b", "c"}}, []any{"x", []any{"y", "z"}}, []data.FieldType{str, jsonType}},
		{"legacy logs body skips an array-first field", true, []any{[]any{"b", "c"}, "a"}, []any{"x", []any{"y", "z"}}, []data.FieldType{jsonType, str}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs := make([]map[string]interface{}, len(tt.host))
			for i := range docs {
				docs[i] = map[string]interface{}{"host": tt.host[i], "message": tt.message[i]}
			}
			fields := processDocsToDataFrameFields(docs, []string{"host", "message"}, es.ConfiguredFields{}, tt.legacyLogs)
			require.Equal(t, tt.want, []data.FieldType{fields[0].Type(), fields[1].Type()})
		})
	}
}
