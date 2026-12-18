package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"
	"github.com/grafana/grafana-plugin-sdk-go/backend/tracing"
	"github.com/grafana/grafana-plugin-sdk-go/config"
)

// Used in logging to mark a stage
const (
	StagePrepareRequest  = "prepareRequest"
	StageDatabaseRequest = "databaseRequest"
	StageParseResponse   = "parseResponse"
)

type DatasourceInfo struct {
	ID                         int64
	HTTPClient                 *http.Client
	URL                        string
	Database                   string
	ConfiguredFields           ConfiguredFields
	Interval                   string
	MaxConcurrentShardRequests int64
	IncludeFrozen              bool
	// clusterInfo is read by concurrent query goroutines and re-detected by
	// the health check when detection failed at instance creation, so access
	// goes through ClusterInfo and SetClusterInfo.
	clusterInfo atomic.Pointer[ClusterInfo]
}

// ClusterInfo returns the detected cluster information, or the zero value
// when detection has not succeeded yet.
func (ds *DatasourceInfo) ClusterInfo() ClusterInfo {
	if ci := ds.clusterInfo.Load(); ci != nil {
		return *ci
	}
	return ClusterInfo{}
}

// SetClusterInfo records the detected cluster information. It is safe to call
// concurrently with ClusterInfo.
func (ds *DatasourceInfo) SetClusterInfo(ci ClusterInfo) {
	ds.clusterInfo.Store(&ci)
}

type ConfiguredFields struct {
	TimeField       string
	LogMessageField string
	LogLevelField   string
}

// Client represents a client which can interact with elasticsearch api
type Client interface {
	GetConfiguredFields() ConfiguredFields
	ExecuteMultisearch(r *MultiSearchRequest) (*MultiSearchResponse, error)
	MultiSearch() *MultiSearchRequestBuilder
	ExecuteEsql(query string, filter Filter) (*EsqlResponse, error)
}

// NewClient creates a new elasticsearch client
var NewClient = func(ctx context.Context, ds *DatasourceInfo, logger log.Logger) (Client, error) {
	logger = logger.FromContext(ctx).With("entity", "client")

	ip, err := NewIndexPattern(ds.Interval, ds.Database)
	if err != nil {
		logger.Error("Failed creating index pattern", "error", err, "interval", ds.Interval, "index", ds.Database)
		return nil, err
	}

	logger.Debug("Creating new client", "configuredFields", fmt.Sprintf("%#v", ds.ConfiguredFields), "interval", ds.Interval, "index", ds.Database)

	return &baseClientImpl{
		logger:           logger,
		ctx:              ctx,
		ds:               ds,
		configuredFields: ds.ConfiguredFields,
		indexPattern:     ip,
		transport:        newHTTPTransport(ctx, ds.HTTPClient, ds.URL, logger),
		encoder:          newRequestEncoder(logger),
		parser:           newResponseParser(logger),
	}, nil
}

type baseClientImpl struct {
	ctx              context.Context
	ds               *DatasourceInfo
	configuredFields ConfiguredFields
	indexPattern     IndexPattern
	logger           log.Logger
	transport        *httpTransport
	encoder          *requestEncoder
	parser           *responseParser
}

func (c *baseClientImpl) GetConfiguredFields() ConfiguredFields {
	return c.configuredFields
}

type multiRequest struct {
	header   map[string]any
	body     any
	interval time.Duration
}

func (c *baseClientImpl) executeBatchRequest(uriPath, uriQuery string, requests []*multiRequest) (*http.Response, error) {
	payload, err := c.encoder.encodeBatchRequests(requests)
	if err != nil {
		return nil, err
	}
	return c.transport.executeBatchRequest(uriPath, uriQuery, payload)
}

func (c *baseClientImpl) ExecuteMultisearch(r *MultiSearchRequest) (*MultiSearchResponse, error) {
	var err error
	multiRequests, err := c.createMultiSearchRequests(r.Requests)
	if err != nil {
		return nil, err
	}

	queryParams := c.getMultiSearchQueryParameters()
	_, span := tracing.DefaultTracer().Start(c.ctx, "datasource.elasticsearch.queryData.executeMultisearch", trace.WithAttributes(
		attribute.String("queryParams", queryParams),
		attribute.String("url", c.ds.URL),
	))
	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}()

	start := time.Now()
	clientRes, err := c.executeBatchRequest("_msearch", queryParams, multiRequests)
	if err != nil {
		status := "error"
		if errors.Is(err, context.Canceled) {
			status = "cancelled"
		}
		lp := []any{"error", err, "status", status, "duration", time.Since(start), "stage", StageDatabaseRequest}
		sourceErr := backend.ErrorWithSource{}
		if errors.As(err, &sourceErr) {
			lp = append(lp, "statusSource", sourceErr.ErrorSource())
		}
		if clientRes != nil {
			lp = append(lp, "statusCode", clientRes.StatusCode)
		}
		c.logger.Error("Error received from Elasticsearch", lp...)
		return nil, err
	}
	res := clientRes
	defer func() {
		if err := res.Body.Close(); err != nil {
			c.logger.Warn("Failed to close response body", "error", err)
		}
	}()

	c.logger.Info("Response received from Elasticsearch", "status", "ok", "statusCode", res.StatusCode, "contentLength", res.ContentLength, "duration", time.Since(start), "stage", StageDatabaseRequest)

	_, resSpan := tracing.DefaultTracer().Start(c.ctx, "datasource.elasticsearch.queryData.executeMultisearch.decodeResponse")
	defer func() {
		if err != nil {
			resSpan.RecordError(err)
			resSpan.SetStatus(codes.Error, err.Error())
		}
		resSpan.End()
	}()

	improvedParsingEnabled := isFeatureEnabled(c.ctx, "elasticsearchImprovedParsing")
	msr, err := c.parser.parseMultiSearchResponse(res.Body, improvedParsingEnabled)
	if err != nil {
		return nil, err
	}

	msr.Status = res.StatusCode

	return msr, nil
}

func (c *baseClientImpl) createMultiSearchRequests(searchRequests []*SearchRequest) ([]*multiRequest, error) {
	multiRequests := []*multiRequest{}

	for _, searchReq := range searchRequests {
		var indexHeader string
		if searchReq.Index != "" {
			indexHeader = searchReq.Index
		} else {
			indices, err := c.indexPattern.GetIndices(searchReq.TimeRange)
			if err != nil {
				err := fmt.Errorf("failed to get indices from index pattern. %s", err)
				return nil, backend.DownstreamError(err)
			}
			indexHeader = strings.Join(indices, ",")
		}
		mr := multiRequest{
			header: map[string]any{
				"search_type":        "query_then_fetch",
				"ignore_unavailable": true,
				"index":              indexHeader,
			},
			body:     searchReq,
			interval: searchReq.Interval,
		}

		multiRequests = append(multiRequests, &mr)
	}

	return multiRequests, nil
}

func (c *baseClientImpl) getMultiSearchQueryParameters() string {
	var qs []string
	// if the build flavor is not serverless, we can use the max concurrent shard requests
	// this is because serverless clusters do not support max concurrent shard requests
	if !c.ds.ClusterInfo().IsServerless() && c.ds.MaxConcurrentShardRequests > 0 {
		qs = append(qs, fmt.Sprintf("max_concurrent_shard_requests=%d", c.ds.MaxConcurrentShardRequests))
	}

	if c.ds.IncludeFrozen {
		qs = append(qs, "ignore_throttled=false")
	}

	return strings.Join(qs, "&")
}

func (c *baseClientImpl) MultiSearch() *MultiSearchRequestBuilder {
	return NewMultiSearchRequestBuilder()
}

func (c *baseClientImpl) ExecuteEsql(query string, filter Filter) (*EsqlResponse, error) {
	var err error

	esqlRequest := EsqlRequest{
		Query:  query,
		Filter: filter,
	}

	payload, err := json.Marshal(esqlRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal ES|QL request: %w", err)
	}

	_, span := tracing.DefaultTracer().Start(c.ctx, "datasource.elasticsearch.queryData.executeEsql", trace.WithAttributes(
		attribute.String("url", c.ds.URL),
	))
	defer func() {
		if err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, err.Error())
		}
		span.End()
	}()

	start := time.Now()
	clientRes, err := c.transport.executeEsqlRequest(payload)
	if err != nil {
		status := "error"
		if errors.Is(err, context.Canceled) {
			status = "cancelled"
		}
		lp := []any{"error", err, "status", status, "duration", time.Since(start), "stage", StageDatabaseRequest}
		sourceErr := backend.ErrorWithSource{}
		if errors.As(err, &sourceErr) {
			lp = append(lp, "statusSource", sourceErr.ErrorSource())
		}
		if clientRes != nil {
			lp = append(lp, "statusCode", clientRes.StatusCode)
		}
		c.logger.Error("Error received from Elasticsearch ES|QL endpoint", lp...)
		return nil, err
	}
	defer func() {
		if err := clientRes.Body.Close(); err != nil {
			c.logger.Warn("Failed to close response body", "error", err)
		}
	}()

	c.logger.Info("Response received from Elasticsearch ES|QL endpoint", "status", "ok", "statusCode", clientRes.StatusCode, "contentLength", clientRes.ContentLength, "duration", time.Since(start), "stage", StageDatabaseRequest)

	// Check for error status codes
	if clientRes.StatusCode >= 400 {
		bodyBytes, _ := io.ReadAll(clientRes.Body)
		return nil, backend.DownstreamError(fmt.Errorf("ES|QL query failed with status %d: %s", clientRes.StatusCode, string(bodyBytes)))
	}

	var esqlResponse EsqlResponse
	dec := json.NewDecoder(clientRes.Body)
	// The processor types each cell from the column metadata. long and
	// unsigned_long values exceed float64 precision, so the digits are kept.
	dec.UseNumber()
	if err := dec.Decode(&esqlResponse); err != nil {
		return nil, backend.DownstreamError(fmt.Errorf("failed to decode ES|QL response: %w", err))
	}

	for _, value := range clientRes.Header.Values("Warning") {
		for _, warning := range splitWarningHeader(value) {
			esqlResponse.Warnings = append(esqlResponse.Warnings, parseWarningHeader(warning))
		}
	}

	return &esqlResponse, nil
}

// splitWarningHeader splits a Warning header value at the commas outside quoted strings, because a proxy
// can combine repeated Warning headers into one comma-separated list (RFC 7230 section 3.2.2).
func splitWarningHeader(value string) []string {
	var warnings []string
	add := func(warning string) {
		if warning = strings.TrimSpace(warning); warning != "" {
			warnings = append(warnings, warning)
		}
	}
	start, quoted := 0, false
	for i := 0; i < len(value); i++ {
		switch {
		case quoted && value[i] == '\\':
			i++
		case value[i] == '"':
			quoted = !quoted
		case !quoted && value[i] == ',':
			add(value[start:i])
			start = i + 1
		}
	}
	add(value[start:])
	return warnings
}

// parseWarningHeader returns the warn-text of an RFC 7234 Warning header value
// (`<code> <agent> "<text>" ["<date>"]`), or the raw value when it does not match.
func parseWarningHeader(value string) string {
	_, rest, ok := strings.Cut(value, " ")
	if !ok {
		return value
	}
	_, rest, ok = strings.Cut(rest, " ")
	if !ok || !strings.HasPrefix(rest, `"`) {
		return value
	}

	var text strings.Builder
	for i := 1; i < len(rest); i++ {
		switch rest[i] {
		case '"':
			return text.String()
		case '\\':
			i++
			if i < len(rest) {
				text.WriteByte(rest[i])
			}
		default:
			text.WriteByte(rest[i])
		}
	}
	return value
}

func isFeatureEnabled(ctx context.Context, feature string) bool {
	return config.GrafanaConfigFromContext(ctx).FeatureToggles().IsEnabled(feature)
}

// StreamMultiSearchResponse processes the JSON response in a streaming fashion
// This is a public wrapper for backward compatibility
func StreamMultiSearchResponse(body io.Reader, msr *MultiSearchResponse) error {
	parser := newResponseParser(log.NewNullLogger())
	return parser.streamMultiSearchResponse(body, msr)
}
