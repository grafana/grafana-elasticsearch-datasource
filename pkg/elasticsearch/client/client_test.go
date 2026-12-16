package client

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/grafana/grafana-elasticsearch-datasource/pkg/elasticsearch/simplejson"
)

func TestClient_ExecuteMultisearch(t *testing.T) {
	t.Run("Given a fake http client and a client with response", func(t *testing.T) {
		var request *http.Request
		var requestBody *bytes.Buffer

		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			request = r
			buf, err := io.ReadAll(r.Body)
			require.NoError(t, err)

			requestBody = bytes.NewBuffer(buf)

			rw.Header().Set("Content-Type", "application/x-ndjson")
			_, err = rw.Write([]byte(
				`{
				"responses": [
					{
						"hits": {	"hits": [], "max_score": 0,	"total": { "value": 4656, "relation": "eq"}	},
						"status": 200
					}
				]
			}`))
			require.NoError(t, err)
			rw.WriteHeader(200)
		}))

		configuredFields := ConfiguredFields{
			TimeField:       "testtime",
			LogMessageField: "line",
			LogLevelField:   "lvl",
		}

		ds := DatasourceInfo{
			URL:                        ts.URL,
			HTTPClient:                 ts.Client(),
			Database:                   "[metrics-]YYYY.MM.DD",
			ConfiguredFields:           configuredFields,
			Interval:                   "Daily",
			MaxConcurrentShardRequests: 6,
			IncludeFrozen:              true,
		}

		from := time.Date(2018, 5, 15, 17, 50, 0, 0, time.UTC)
		to := time.Date(2018, 5, 15, 17, 55, 0, 0, time.UTC)
		timeRange := backend.TimeRange{
			From: from,
			To:   to,
		}

		c, err := NewClient(context.Background(), &ds, log.New())
		require.NoError(t, err)
		require.NotNil(t, c)

		t.Cleanup(func() {
			ts.Close()
		})

		ms, err := createMultisearchForTest(t, c, timeRange)
		require.NoError(t, err)
		res, err := c.ExecuteMultisearch(ms)
		require.NoError(t, err)

		require.NotNil(t, request)
		assert.Equal(t, http.MethodPost, request.Method)
		assert.Equal(t, "/_msearch", request.URL.Path)
		assert.Equal(t, "max_concurrent_shard_requests=6&ignore_throttled=false", request.URL.RawQuery)

		require.NotNil(t, requestBody)

		headerBytes, err := requestBody.ReadBytes('\n')
		require.NoError(t, err)
		bodyBytes := requestBody.Bytes()

		jHeader, err := simplejson.NewJson(headerBytes)
		require.NoError(t, err)

		jBody, err := simplejson.NewJson(bodyBytes)
		require.NoError(t, err)

		assert.Equal(t, "metrics-2018.05.15", jHeader.Get("index").MustString())
		assert.True(t, jHeader.Get("ignore_unavailable").MustBool(false))
		assert.Equal(t, "query_then_fetch", jHeader.Get("search_type").MustString())
		assert.Empty(t, jHeader.Get("max_concurrent_shard_requests"))
		assert.False(t, jHeader.Get("ignore_throttled").MustBool())

		assert.Equal(t, "15000*@hostname", jBody.GetPath("aggs", "2", "aggs", "1", "avg", "script").MustString())

		assert.Equal(t, "15s", jBody.GetPath("aggs", "2", "date_histogram", "fixed_interval").MustString())

		assert.Equal(t, 200, res.Status)
		require.Len(t, res.Responses, 1)
	})

	t.Run("Given a fake http client, 2 queries and a client with response", func(t *testing.T) {
		var requestBody *bytes.Buffer
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			buf, err := io.ReadAll(r.Body)
			require.NoError(t, err)

			requestBody = bytes.NewBuffer(buf)

			rw.Header().Set("Content-Type", "application/x-ndjson")
			_, err = rw.Write([]byte(
				`{
				"responses": [
					{
						"hits": {	"hits": [], "max_score": 0,	"total": { "value": 4656, "relation": "eq"}	},
						"status": 200
					}
				]
			}`))
			require.NoError(t, err)
			rw.WriteHeader(200)
		}))

		configuredFields := ConfiguredFields{
			TimeField:       "testtime",
			LogMessageField: "line",
			LogLevelField:   "lvl",
		}

		ds := DatasourceInfo{
			URL:                        ts.URL,
			HTTPClient:                 ts.Client(),
			Database:                   "[metrics-]YYYY.MM.DD",
			ConfiguredFields:           configuredFields,
			Interval:                   "Daily",
			MaxConcurrentShardRequests: 6,
			IncludeFrozen:              true,
		}

		from := time.Date(2018, 5, 15, 17, 50, 0, 0, time.UTC)
		to := time.Date(2018, 5, 15, 17, 55, 0, 0, time.UTC)
		timeRange := backend.TimeRange{
			From: from,
			To:   to,
		}

		from2 := time.Date(2018, 5, 17, 17, 50, 0, 0, time.UTC)
		to2 := time.Date(2018, 5, 17, 17, 55, 0, 0, time.UTC)
		timeRange2 := backend.TimeRange{
			From: from2,
			To:   to2,
		}

		c, err := NewClient(context.Background(), &ds, log.New())
		require.NoError(t, err)
		require.NotNil(t, c)

		t.Cleanup(func() {
			ts.Close()
		})

		ms, err := createMultisearchWithMultipleQueriesForTest(t, c, timeRange, timeRange2)
		require.NoError(t, err)
		_, err = c.ExecuteMultisearch(ms)
		require.NoError(t, err)

		require.NotNil(t, requestBody)

		bodyString := requestBody.String()
		require.Contains(t, bodyString, "metrics-2018.05.15")
		require.Contains(t, bodyString, "metrics-2018.05.17")
	})

	t.Run("Should return DownstreamError when index is invalid", func(t *testing.T) {
		ds := &DatasourceInfo{
			URL:      "test",
			Database: "index-with-no-pattern",
			Interval: intervalMonthly,
		}

		c, err := NewClient(context.Background(), ds, log.NewNullLogger())
		require.NoError(t, err)

		_, err = c.ExecuteMultisearch(&MultiSearchRequest{Requests: []*SearchRequest{{}}})
		assert.Equal(t, "failed to get indices from index pattern. invalid index pattern index-with-no-pattern. Specify an index with a time pattern or select 'No pattern'", err.Error())
		require.True(t, backend.IsDownstreamError(err))
	})

	t.Run("Should return DownstreamError when decoding response fails", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Content-Type", "application/x-ndjson")
			_, err := rw.Write([]byte(`{"invalid`))
			require.NoError(t, err)
			rw.WriteHeader(200)
		}))

		ds := &DatasourceInfo{
			URL:        ts.URL,
			Database:   "[metrics-]YYYY.MM.DD",
			HTTPClient: ts.Client(),
		}

		c, err := NewClient(context.Background(), ds, log.NewNullLogger())
		require.NoError(t, err)

		t.Cleanup(func() {
			ts.Close()
		})

		_, err = c.ExecuteMultisearch(&MultiSearchRequest{})
		require.Error(t, err)
		require.True(t, backend.IsDownstreamError(err))
	})
}

func TestClient_Index(t *testing.T) {
	tt := []struct {
		name                string
		indexInDatasource   string
		patternInDatasource string
		indexInRequest      string
	}{
		{
			name:                "empty string",
			indexInDatasource:   "",
			patternInDatasource: "",
			indexInRequest:      "",
		},
		{
			name:                "single string",
			indexInDatasource:   "logs-*",
			patternInDatasource: "",
			indexInRequest:      "logs-*",
		},
		{
			name:                "daily pattern",
			indexInDatasource:   "[logs-]YYYY.MM.DD",
			patternInDatasource: "Daily",
			indexInRequest:      "logs-2018.05.10,logs-2018.05.11,logs-2018.05.12",
		},
	}

	for _, test := range tt {
		t.Run(test.name, func(t *testing.T) {
			var request *http.Request
			var requestBody *bytes.Buffer

			ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				request = r
				buf, err := io.ReadAll(r.Body)
				require.NoError(t, err)

				requestBody = bytes.NewBuffer(buf)

				rw.Header().Set("Content-Type", "application/x-ndjson")
				_, err = rw.Write([]byte(
					`{
				"responses": [
					{
						"hits": {	"hits": [], "max_score": 0,	"total": { "value": 4656, "relation": "eq"}	},
						"status": 200
					}
				]
			}`))
				require.NoError(t, err)
				rw.WriteHeader(200)
			}))

			configuredFields := ConfiguredFields{
				TimeField:       "testtime",
				LogMessageField: "line",
				LogLevelField:   "lvl",
			}

			ds := DatasourceInfo{
				URL:                        ts.URL,
				HTTPClient:                 ts.Client(),
				Database:                   test.indexInDatasource,
				ConfiguredFields:           configuredFields,
				Interval:                   test.patternInDatasource,
				MaxConcurrentShardRequests: 6,
				IncludeFrozen:              true,
			}

			from := time.Date(2018, 5, 10, 17, 50, 0, 0, time.UTC)
			to := time.Date(2018, 5, 12, 17, 55, 0, 0, time.UTC)
			timeRange := backend.TimeRange{
				From: from,
				To:   to,
			}

			c, err := NewClient(context.Background(), &ds, log.New())
			require.NoError(t, err)
			require.NotNil(t, c)

			t.Cleanup(func() {
				ts.Close()
			})

			ms, err := createMultisearchForTest(t, c, timeRange)
			require.NoError(t, err)
			_, err = c.ExecuteMultisearch(ms)
			require.NoError(t, err)

			require.NotNil(t, request)
			require.NotNil(t, requestBody)

			headerBytes, err := requestBody.ReadBytes('\n')
			require.NoError(t, err)

			jHeader, err := simplejson.NewJson(headerBytes)
			require.NoError(t, err)

			assert.Equal(t, test.indexInRequest, jHeader.Get("index").MustString())
		})
	}
}

func TestStreamMultiSearchResponse_Success(t *testing.T) {
	jsonBody := `
    {
        "responses": [
            { "hits": { "hits": [] } },
            { "hits": { "hits": [] } }
        ]
    }`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(msr.Responses) != 2 {
		t.Errorf("expected 2 responses, got %d", len(msr.Responses))
	}
}

func TestStreamMultiSearchResponse_MalformedJSON(t *testing.T) {
	jsonBody := `
    {
        "responses": [
            { "hits": { "hits": [] } }
    ` // Missing closing braces

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err == nil {
		t.Fatalf("expected an error, got none")
	}
}

func TestStreamMultiSearchResponse_MissingResponses(t *testing.T) {
	jsonBody := `
    {
        "something_else": [
            { "hits": { "hits": [] } }
        ]
    }`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(msr.Responses) != 0 {
		t.Errorf("expected 0 responses, got %d", len(msr.Responses))
	}
}

func TestStreamMultiSearchResponse_EmptyBody(t *testing.T) {
	jsonBody := `{}`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(msr.Responses) != 0 {
		t.Errorf("expected 0 responses, got %d", len(msr.Responses))
	}
}

func TestStreamMultiSearchResponse_InvalidJSONStart(t *testing.T) {
	jsonBody := `invalid_json`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err == nil {
		t.Fatalf("expected an error due to invalid JSON, got none")
	}
}

func TestStreamMultiSearchResponse_InvalidHitsField(t *testing.T) {
	jsonBody := `
    {
        "responses": [
            { "hits": "invalid_string_value" }
        ]
    }`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err == nil {
		t.Fatalf("expected an error due to invalid 'hits' field, got none")
	}

	if err.Error() != "expected '{' for hits object, got invalid_string_value" {
		t.Errorf("unexpected error message: %v", err)
	}
}

func TestStreamMultiSearchResponse_InvalidHitElement(t *testing.T) {
	jsonBody := `
    {
        "responses": [
            { "hits": { "hits": ["invalid_element"] } }
        ]
    }`

	msr := &MultiSearchResponse{}
	err := StreamMultiSearchResponse(strings.NewReader(jsonBody), msr)

	if err == nil {
		t.Fatalf("expected an error due to invalid element in 'hits' array, got none")
	}

	expected := "json: cannot unmarshal string into Go value of type map[string]interface {}"
	if err.Error() != expected {
		t.Errorf("unexpected error message: expected %v, got %v", expected, err)
	}
}

func TestStreamMultiSearchResponse_ErrorHandling(t *testing.T) {
	t.Run("Given invalid elasticsearch responses", func(t *testing.T) {
		t.Run("When response is invalid JSON", func(t *testing.T) {
			msr := &MultiSearchResponse{}
			err := StreamMultiSearchResponse(strings.NewReader(`abc`), msr)

			require.Error(t, err)
			require.True(t, backend.IsDownstreamError(err))
		})
	})

	t.Run("Given a client with invalid response", func(t *testing.T) {
		ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
			rw.Header().Set("Content-Type", "application/x-ndjson")
			_, err := rw.Write([]byte(`{"invalid`))
			require.NoError(t, err)
			rw.WriteHeader(200)
		}))

		ds := &DatasourceInfo{
			URL:        ts.URL,
			Database:   "[metrics-]YYYY.MM.DD",
			HTTPClient: ts.Client(),
		}

		c, err := NewClient(context.Background(), ds, log.NewNullLogger())
		require.NoError(t, err)

		t.Cleanup(func() {
			ts.Close()
		})

		t.Run("When executing multi search with invalid response", func(t *testing.T) {
			_, err = c.ExecuteMultisearch(&MultiSearchRequest{})
			require.Error(t, err)
			require.True(t, backend.IsDownstreamError(err))
		})
	})
}

func createMultisearchForTest(t *testing.T, c Client, timeRange backend.TimeRange) (*MultiSearchRequest, error) {
	t.Helper()

	msb := c.MultiSearch()
	s := msb.Search(15*time.Second, timeRange)
	s.Agg().DateHistogram("2", "@timestamp", func(a *DateHistogramAgg, ab AggBuilder) {
		a.FixedInterval = "$__interval"

		ab.Metric("1", "avg", "@hostname", func(a *MetricAggregation) {
			a.Settings["script"] = "$__interval_ms*@hostname"
		})
	})
	return msb.Build()
}

func createMultisearchWithMultipleQueriesForTest(t *testing.T, c Client, firstTimeRange backend.TimeRange, secondTimeRange backend.TimeRange) (*MultiSearchRequest, error) {
	t.Helper()

	msb := c.MultiSearch()
	s1 := msb.Search(15*time.Second, firstTimeRange)
	s1.Agg().DateHistogram("2", "@timestamp", func(a *DateHistogramAgg, ab AggBuilder) {
		a.FixedInterval = "$__interval"

		ab.Metric("1", "avg", "@hostname", func(a *MetricAggregation) {
			a.Settings["script"] = "$__interval_ms*@hostname"
		})
	})

	s2 := msb.Search(15*time.Second, secondTimeRange)
	s2.Agg().DateHistogram("2", "@timestamp", func(a *DateHistogramAgg, ab AggBuilder) {
		a.FixedInterval = "$__interval"

		ab.Metric("1", "avg", "@hostname", func(a *MetricAggregation) {
			a.Settings["script"] = "$__interval_ms*@hostname"
		})
	})

	return msb.Build()
}

func TestClient_ExecuteEsql_SendsFilter(t *testing.T) {
	var requestBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		var err error
		requestBody, err = io.ReadAll(r.Body)
		require.NoError(t, err)
		rw.Header().Set("Content-Type", "application/json")
		_, err = rw.Write([]byte(`{"columns":[{"name":"n","type":"long"}],"values":[[433]]}`))
		require.NoError(t, err)
	}))
	t.Cleanup(ts.Close)

	ds := DatasourceInfo{
		URL:        ts.URL,
		HTTPClient: ts.Client(),
		Database:   "logs",
	}
	c, err := NewClient(context.Background(), &ds, log.New())
	require.NoError(t, err)

	_, err = c.ExecuteEsql("FROM logs | STATS n = COUNT(*)", &RangeFilter{
		Key:    "@timestamp",
		Gte:    1796306400000,
		Lte:    1796308800000,
		Format: DateFormatEpochMS,
	})
	require.NoError(t, err)

	require.JSONEq(t, `{
		"query": "FROM logs | STATS n = COUNT(*)",
		"filter": {"range": {"@timestamp": {"gte": 1796306400000, "lte": 1796308800000, "format": "epoch_millis"}}}
	}`, string(requestBody))
}

func TestClient_ExecuteEsql_DecodesIntegersExactly(t *testing.T) {
	var requestPath string
	var requestBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		requestPath = r.URL.Path
		var err error
		requestBody, err = io.ReadAll(r.Body)
		require.NoError(t, err)
		rw.Header().Set("Content-Type", "application/json")
		// Captured from Elasticsearch 9.3.1: unsigned_long and long values above 2^53.
		_, err = rw.Write([]byte(`{"took":281,"is_partial":false,"columns":[{"name":"@timestamp","type":"date"},{"name":"job_id","type":"unsigned_long"},{"name":"big_long","type":"long"},{"name":"ratio","type":"double"},{"name":"name","type":"keyword"}],"values":[["2026-10-01T00:00:00.000Z",18446744073709551615,9007199254740993,1.5,"a"],["2026-10-01T00:02:00.000Z",9223372036854775808,-9007199254740993,1.0E21,"c"]]}`))
		require.NoError(t, err)
	}))
	t.Cleanup(ts.Close)

	ds := DatasourceInfo{
		URL:        ts.URL,
		HTTPClient: ts.Client(),
		Database:   "issue430",
	}
	c, err := NewClient(context.Background(), &ds, log.New())
	require.NoError(t, err)

	res, err := c.ExecuteEsql("FROM issue430", nil)
	require.NoError(t, err)

	require.Equal(t, "/_query", requestPath)
	require.JSONEq(t, `{"query":"FROM issue430"}`, string(requestBody))
	require.Equal(t, []EsqlColumn{
		{Name: "@timestamp", Type: "date"},
		{Name: "job_id", Type: "unsigned_long"},
		{Name: "big_long", Type: "long"},
		{Name: "ratio", Type: "double"},
		{Name: "name", Type: "keyword"},
	}, res.Columns)
	require.Equal(t, [][]any{
		{"2026-10-01T00:00:00.000Z", json.Number("18446744073709551615"), json.Number("9007199254740993"), json.Number("1.5"), "a"},
		{"2026-10-01T00:02:00.000Z", json.Number("9223372036854775808"), json.Number("-9007199254740993"), json.Number("1.0E21"), "c"},
	}, res.Values)
	require.Empty(t, res.Warnings)
}

func TestClient_ExecuteEsql_ReadsWarningHeaders(t *testing.T) {
	limit := `299 Elasticsearch-9.3.1-0dd66e5 "No limit defined, adding default limit of [1000]"`
	failure := `299 Elasticsearch-9.3.1-0dd66e5 "Line 1:35: evaluation of [TO_LONG(host)] failed, treating result as null. Only first 20 failures recorded."`
	tests := []struct {
		name    string
		headers []string
	}{
		{name: "one header per warning", headers: []string{limit, failure}},
		{name: "warnings a proxy combined into one header", headers: []string{limit + ", " + failure}},
		{name: "combined warnings with dates", headers: []string{limit + ` "Wed, 02 Dec 2026 10:00:00 GMT", ` + failure}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ts := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
				rw.Header().Set("Content-Type", "application/json")
				for _, h := range tt.headers {
					rw.Header().Add("Warning", h)
				}
				_, err := rw.Write([]byte(`{"columns":[{"name":"x","type":"long"}],"values":[[null]]}`))
				require.NoError(t, err)
			}))
			t.Cleanup(ts.Close)

			ds := DatasourceInfo{
				URL:        ts.URL,
				HTTPClient: ts.Client(),
				Database:   "logs",
			}
			c, err := NewClient(context.Background(), &ds, log.New())
			require.NoError(t, err)

			res, err := c.ExecuteEsql("FROM logs | EVAL x = TO_LONG(host) | KEEP x", nil)
			require.NoError(t, err)

			require.Equal(t, []string{
				"No limit defined, adding default limit of [1000]",
				"Line 1:35: evaluation of [TO_LONG(host)] failed, treating result as null. Only first 20 failures recorded.",
			}, res.Warnings)
		})
	}
}

func TestSplitWarningHeader(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  []string
	}{
		{name: "one warning", value: `299 a "x, y"`, want: []string{`299 a "x, y"`}},
		{name: "escaped quote before a comma", value: `299 a "say \"hi, there\"", 299 a "z"`, want: []string{`299 a "say \"hi, there\""`, `299 a "z"`}},
		{name: "empty list elements", value: `299 a "x", , 299 a "z",`, want: []string{`299 a "x"`, `299 a "z"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, splitWarningHeader(tt.value))
		})
	}
}

func TestParseWarningHeader(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{
			name:  "warn-text",
			value: `299 Elasticsearch-9.3.1-0dd66e5 "No limit defined, adding default limit of [1000]"`,
			want:  "No limit defined, adding default limit of [1000]",
		},
		{
			name:  "escaped quotes and backslashes",
			value: `299 Elasticsearch-8.19.0-abc "Cannot parse [\"a\\b\"]"`,
			want:  `Cannot parse ["a\b"]`,
		},
		{
			name:  "date suffix",
			value: `299 Elasticsearch-8.19.0-abc "field [x] is deprecated" "Wed, 02 Dec 2026 10:00:00 GMT"`,
			want:  "field [x] is deprecated",
		},
		{
			name:  "unquoted text",
			value: "299 Elasticsearch-9.3.1-abc no quotes",
			want:  "299 Elasticsearch-9.3.1-abc no quotes",
		},
		{
			name:  "unterminated quote",
			value: `299 Elasticsearch-9.3.1-abc "never closed`,
			want:  `299 Elasticsearch-9.3.1-abc "never closed`,
		},
		{
			name:  "no agent",
			value: "something went wrong",
			want:  "something went wrong",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.want, parseWarningHeader(tt.value))
		})
	}
}
