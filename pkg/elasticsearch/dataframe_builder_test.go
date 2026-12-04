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
	configuredFields := es.ConfiguredFields{LogMessageField: "message"}
	tests := []struct {
		name     string
		prop     string
		values   []any
		wantType data.FieldType
	}{
		{"scalar first, array later", "host", []any{"a", []any{"b", "c"}}, data.FieldTypeJSON.NullableType()},
		{"array first", "host", []any{[]any{"b", "c"}, "a"}, data.FieldTypeJSON.NullableType()},
		{"no arrays", "host", []any{"a", nil}, data.FieldTypeNullableString},
		{"message field stays a string", "message", []any{"a", []any{"b", "c"}}, data.FieldTypeNullableString},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			docs := make([]map[string]interface{}, len(tt.values))
			for i, v := range tt.values {
				docs[i] = map[string]interface{}{tt.prop: v}
			}
			fields := processDocsToDataFrameFields(docs, []string{tt.prop}, configuredFields)
			require.Equal(t, tt.wantType, fields[0].Type())
		})
	}
}
