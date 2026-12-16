package featureflags

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/config"
	"github.com/open-feature/go-sdk/openfeature"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

// ofrepHandler serves the single-flag OFREP evaluation endpoint, replying with
// the given status and body and counting requests.
func ofrepHandler(t *testing.T, status int, body map[string]any, requests *atomic.Int64) http.Handler {
	t.Helper()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		require.Equal(t, http.MethodPost, r.Method)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		require.NoError(t, json.NewEncoder(w).Encode(body))
	})
}

func enabledResponse(flag string) map[string]any {
	return map[string]any{
		"value":   true,
		"key":     flag,
		"reason":  "TARGETING_MATCH",
		"variant": "enabled",
	}
}

func disabledResponse(flag string) map[string]any {
	return map[string]any{
		"value":   false,
		"key":     flag,
		"reason":  "DEFAULT",
		"variant": "disabled",
	}
}

// isEnabledAfterRefresh starts a refresh, waits for it, and returns the refreshed answer.
func isEnabledAfterRefresh(ctx context.Context, c *Client, flag string) bool {
	c.IsEnabled(ctx, flag)
	c.refreshes.Wait()
	return c.IsEnabled(ctx, flag)
}

func expireEntries(c *Client) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.cache {
		e.expires = time.Time{}
		c.cache[k] = e
	}
}

// ageEntries moves every entry's expiry and stale limit d into the past.
func ageEntries(c *Client, d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.cache {
		e.expires = e.expires.Add(-d)
		if !e.staleUntil.IsZero() {
			e.staleUntil = e.staleUntil.Add(-d)
		}
		c.cache[k] = e
	}
}

func refreshInFlight(ctx context.Context, c *Client, flag string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	_, ok := c.refreshing[cacheKey(flag, c.target(ctx))]
	return ok
}

// holdableServer answers LogsDataplane evaluations with enabledResponse, or
// FLAG_NOT_FOUND while missing is set, and waits to answer while held.
type holdableServer struct {
	*httptest.Server
	requests atomic.Int64
	missing  atomic.Bool
	held     atomic.Pointer[chan struct{}]
}

func newHoldableServer(t *testing.T) *holdableServer {
	t.Helper()
	s := &holdableServer{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.requests.Add(1)
		if ch := s.held.Load(); ch != nil {
			<-*ch
		}
		w.Header().Set("Content-Type", "application/json")
		if s.missing.Load() {
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"key": LogsDataplane, "errorCode": "FLAG_NOT_FOUND"})
			return
		}
		_ = json.NewEncoder(w).Encode(enabledResponse(LogsDataplane))
	}))
	t.Cleanup(s.Close)
	return s
}

// hold makes the server wait to answer until release is called.
func (s *holdableServer) hold(t *testing.T) (release func()) {
	t.Helper()
	ch := make(chan struct{})
	s.held.Store(&ch)
	release = sync.OnceFunc(func() { close(ch) })
	t.Cleanup(release)
	return release
}

func cachedEntry(ctx context.Context, c *Client, flag string) cacheEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cache[cacheKey(flag, c.target(ctx))]
}

func TestClientIsEnabled(t *testing.T) {
	tests := []struct {
		name     string
		status   int
		body     map[string]any
		expected bool
	}{
		{
			name:     "enabled flag returns true",
			status:   http.StatusOK,
			body:     enabledResponse(LogsDataplane),
			expected: true,
		},
		{
			name:     "disabled flag returns false",
			status:   http.StatusOK,
			body:     disabledResponse(LogsDataplane),
			expected: false,
		},
		{
			name:     "undefined flag fails closed",
			status:   http.StatusNotFound,
			body:     map[string]any{"key": LogsDataplane, "errorCode": "FLAG_NOT_FOUND", "errorDetails": "flag not found"},
			expected: false,
		},
		{
			name:     "server error fails closed",
			status:   http.StatusInternalServerError,
			body:     map[string]any{"errorDetails": "boom"},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int64
			server := httptest.NewServer(ofrepHandler(t, tt.status, tt.body, &requests))
			t.Cleanup(server.Close)

			require.Equal(t, tt.expected, isEnabledAfterRefresh(context.Background(), NewClient(server.URL), LogsDataplane))
		})
	}
}

func TestClientIsEnabledUnreachableFailsClosed(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	server.Close()

	require.False(t, isEnabledAfterRefresh(context.Background(), NewClient(server.URL), LogsDataplane))
}

func TestClientCachesEvaluations(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   map[string]any
	}{
		{name: "successful evaluations are cached", status: http.StatusOK, body: enabledResponse(LogsDataplane)},
		{name: "failed evaluations are cached", status: http.StatusNotFound, body: map[string]any{"key": LogsDataplane, "errorCode": "FLAG_NOT_FOUND"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var requests atomic.Int64
			server := httptest.NewServer(ofrepHandler(t, tt.status, tt.body, &requests))
			t.Cleanup(server.Close)

			client := NewClient(server.URL)
			first := isEnabledAfterRefresh(context.Background(), client, LogsDataplane)
			second := isEnabledAfterRefresh(context.Background(), client, LogsDataplane)
			require.Equal(t, first, second)
			require.Equal(t, int64(1), requests.Load())
		})
	}
}

func TestClientFirstQueryWaitsForAnswer(t *testing.T) {
	server := newHoldableServer(t)

	require.True(t, NewClient(server.URL).IsEnabled(context.Background(), LogsDataplane))
	require.Equal(t, int64(1), server.requests.Load())
}

func TestClientCanceledCallerDoesNotPoisonCache(t *testing.T) {
	server := newHoldableServer(t)
	release := server.hold(t)
	canceled, cancel := context.WithCancelCause(context.Background())
	client := NewClient(server.URL)

	var query sync.WaitGroup
	got := true
	query.Go(func() { got = client.IsEnabled(canceled, LogsDataplane) })
	require.Eventually(t, func() bool { return server.requests.Load() == 1 }, time.Second, time.Millisecond)
	cancel(errors.New("caller abandoned the query"))
	query.Wait()
	require.False(t, got)

	release()
	client.refreshes.Wait()
	require.True(t, client.IsEnabled(context.Background(), LogsDataplane))
	require.Equal(t, int64(1), server.requests.Load())
}

func TestClientFailedFirstRefreshDoesNotWait(t *testing.T) {
	server := newHoldableServer(t)
	server.missing.Store(true)
	ctx := context.Background()
	client := NewClient(server.URL)
	require.False(t, client.IsEnabled(ctx, LogsDataplane))

	server.missing.Store(false)
	release := server.hold(t)
	expireEntries(client)
	require.False(t, client.IsEnabled(ctx, LogsDataplane))
	require.True(t, refreshInFlight(ctx, client, LogsDataplane), "the query returned before the refresh finished")

	release()
	client.refreshes.Wait()
	require.True(t, client.IsEnabled(ctx, LogsDataplane))
}

func TestClientDoesNotServeAnswerPastStaleLimit(t *testing.T) {
	ctx := context.Background()

	t.Run("while its refresh is held", func(t *testing.T) {
		server := newHoldableServer(t)
		client := NewClient(server.URL)
		require.True(t, client.IsEnabled(ctx, LogsDataplane))

		release := server.hold(t)
		expireEntries(client)
		require.True(t, client.IsEnabled(ctx, LogsDataplane), "inside the stale limit")
		ageEntries(client, defaultCacheTTL+maxStale)
		ended, end := context.WithCancelCause(ctx)
		end(errors.New("query ended"))
		require.False(t, client.IsEnabled(ended, LogsDataplane), "past the stale limit")

		release()
		client.refreshes.Wait()
		require.True(t, client.IsEnabled(ctx, LogsDataplane))
	})

	t.Run("after no queries for longer than the stale limit", func(t *testing.T) {
		server := newHoldableServer(t)
		client := NewClient(server.URL)
		require.True(t, client.IsEnabled(ctx, LogsDataplane))

		server.missing.Store(true)
		ageEntries(client, defaultCacheTTL+maxStale)
		require.False(t, client.IsEnabled(ctx, LogsDataplane))
	})
}

func TestClientCachesPerTenant(t *testing.T) {
	var requests atomic.Int64
	server := httptest.NewServer(ofrepHandler(t, http.StatusOK, enabledResponse(LogsDataplane), &requests))
	t.Cleanup(server.Close)

	client := NewClient(server.URL)
	ctxA := metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "stacks-111"))
	ctxB := metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "stacks-222"))

	isEnabledAfterRefresh(ctxA, client, LogsDataplane)
	isEnabledAfterRefresh(ctxB, client, LogsDataplane)
	isEnabledAfterRefresh(ctxA, client, LogsDataplane)
	require.Equal(t, int64(2), requests.Load())
}

func TestEvaluationContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		expected map[string]any
	}{
		{
			name: "multi-tenant bare stack id normalises to stack namespace",
			ctx:  metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "123456")),
			expected: map[string]any{
				"targetingKey": "stacks-123456",
				"namespace":    "stacks-123456",
				"stackId":      "123456",
			},
		},
		{
			name: "stacks-prefixed tenant accepted as-is",
			ctx:  metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "stacks-123456")),
			expected: map[string]any{
				"targetingKey": "stacks-123456",
				"namespace":    "stacks-123456",
				"stackId":      "123456",
			},
		},
		{
			name: "non-stack tenant omits stackId",
			ctx:  metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "some-tenant")),
			expected: map[string]any{
				"targetingKey": "some-tenant",
				"namespace":    "some-tenant",
			},
		},
		{
			name: "single-tenant cloud instance targets by slug from app URL",
			ctx: config.WithGrafanaConfig(context.Background(), config.NewGrafanaCfg(map[string]string{
				config.AppURL: "https://myslug.grafana.net/",
			})),
			expected: map[string]any{
				"targetingKey": "myslug",
				"slug":         "myslug",
			},
		},
		{
			name: "tenant metadata wins over app URL",
			ctx: metadata.NewIncomingContext(
				config.WithGrafanaConfig(context.Background(), config.NewGrafanaCfg(map[string]string{
					config.AppURL: "https://myslug.grafana.net/",
				})),
				metadata.Pairs(tenantIDMetadataKey, "9"),
			),
			expected: map[string]any{
				"targetingKey": "stacks-9",
				"namespace":    "stacks-9",
				"stackId":      "9",
			},
		},
		{
			name: "self-managed app URL yields no targeting attributes",
			ctx: config.WithGrafanaConfig(context.Background(), config.NewGrafanaCfg(map[string]string{
				config.AppURL: "https://grafana.example.com/",
			})),
			expected: map[string]any{},
		},
		{
			name:     "no identifiers yields no targeting attributes",
			ctx:      context.Background(),
			expected: map[string]any{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluationContext(tt.ctx)
			require.Equal(t, len(tt.expected), len(got))
			for k, v := range tt.expected {
				require.Equal(t, v, got[k], "attribute %q", k)
			}
		})
	}
}

func TestEvaluationRequestCarriesContext(t *testing.T) {
	var captured map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.NoError(t, json.NewDecoder(r.Body).Decode(&captured))
		w.Header().Set("Content-Type", "application/json")
		require.NoError(t, json.NewEncoder(w).Encode(enabledResponse(LogsDataplane)))
	}))
	t.Cleanup(server.Close)

	ctx := metadata.NewIncomingContext(context.Background(), metadata.Pairs(tenantIDMetadataKey, "42"))
	require.True(t, isEnabledAfterRefresh(ctx, NewClient(server.URL), LogsDataplane))

	evalCtx, ok := captured["context"].(map[string]any)
	require.True(t, ok, "request body should carry an evaluation context, got %v", captured)
	require.Equal(t, "stacks-42", evalCtx["targetingKey"])
	require.Equal(t, "stacks-42", evalCtx["namespace"])
	require.Equal(t, "42", evalCtx["stackId"])
}

func TestResolveBaseURL(t *testing.T) {
	t.Run("defaults to the in-cluster GOFF service", func(t *testing.T) {
		t.Setenv(ofrepURLEnvVar, "")
		baseURL, explicit := resolveBaseURL()
		require.Equal(t, defaultOFREPURL, baseURL)
		require.False(t, explicit)
		require.False(t, newDefaultClient().explicitURL)
	})

	t.Run("environment variable overrides the default", func(t *testing.T) {
		t.Setenv(ofrepURLEnvVar, "http://localhost:1031")
		baseURL, explicit := resolveBaseURL()
		require.Equal(t, "http://localhost:1031", baseURL)
		require.True(t, explicit)
		require.True(t, newDefaultClient().explicitURL)
	})
}

func TestRoutineFailure(t *testing.T) {
	cloud := openfeature.FlattenedContext{openfeature.TargetingKey: "stacks-1"}
	tests := []struct {
		name        string
		explicitURL bool
		evalCtx     openfeature.FlattenedContext
		routine     bool
	}{
		{name: "default URL outside cloud is routine", explicitURL: false, evalCtx: openfeature.FlattenedContext{}, routine: true},
		{name: "configured URL is noteworthy", explicitURL: true, evalCtx: openfeature.FlattenedContext{}, routine: false},
		{name: "cloud identity is noteworthy", explicitURL: false, evalCtx: cloud, routine: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			require.Equal(t, tt.routine, routineFailure(tt.explicitURL, tt.evalCtx))
		})
	}
}

func TestSlugFromAppURL(t *testing.T) {
	tests := []struct {
		appURL   string
		expected string
	}{
		{appURL: "https://myslug.grafana.net/", expected: "myslug"},
		{appURL: "https://myslug.grafana-dev.net", expected: "myslug"},
		{appURL: "https://myslug.grafana-ops.net/", expected: "myslug"},
		{appURL: "https://myslug.grafana.net:3000/", expected: "myslug"},
		{appURL: "https://a.b.grafana.net/", expected: ""},
		{appURL: "https://grafana.example.com/", expected: ""},
		{appURL: "https://grafana.net/", expected: ""},
		{appURL: "://not-a-url", expected: ""},
		{appURL: "", expected: ""},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%q", tt.appURL), func(t *testing.T) {
			require.Equal(t, tt.expected, slugFromAppURL(tt.appURL))
		})
	}
}

func TestClientEvaluationMetrics(t *testing.T) {
	tests := []struct {
		name        string
		flag        string
		status      int
		body        func(flag string) map[string]any
		wantOutcome string
	}{
		{
			name:        "miss then hit",
			flag:        "test.metrics-miss-then-hit",
			status:      http.StatusOK,
			body:        enabledResponse,
			wantOutcome: outcomeMiss,
		},
		{
			name:   "evaluation error",
			flag:   "test.metrics-error",
			status: http.StatusNotFound,
			body: func(flag string) map[string]any {
				return map[string]any{"key": flag, "errorCode": "FLAG_NOT_FOUND"}
			},
			wantOutcome: outcomeError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The counters are package globals on the default registry, so each
			// case uses its own flag key and asserts deltas, which keeps
			// repeated runs (-count=N) green.
			var requests atomic.Int64
			server := httptest.NewServer(ofrepHandler(t, tt.status, tt.body(tt.flag), &requests))
			t.Cleanup(server.Close)

			outcomeBefore := testutil.ToFloat64(evaluationsTotal.WithLabelValues(tt.flag, tt.wantOutcome))
			hitBefore := testutil.ToFloat64(evaluationsTotal.WithLabelValues(tt.flag, outcomeHit))
			samplesBefore := histogramSampleCount(t, tt.flag)

			isEnabledAfterRefresh(context.Background(), NewClient(server.URL), tt.flag)

			require.Equal(t, float64(1), testutil.ToFloat64(evaluationsTotal.WithLabelValues(tt.flag, tt.wantOutcome))-outcomeBefore)
			require.Equal(t, float64(1), testutil.ToFloat64(evaluationsTotal.WithLabelValues(tt.flag, outcomeHit))-hitBefore)
			require.Equal(t, uint64(1), histogramSampleCount(t, tt.flag)-samplesBefore)
		})
	}
}

func histogramSampleCount(t *testing.T, flag string) uint64 {
	t.Helper()
	hist, err := requestDurationSeconds.GetMetricWithLabelValues(flag)
	require.NoError(t, err)
	var m dto.Metric
	require.NoError(t, hist.(prometheus.Metric).Write(&m))
	return m.GetHistogram().GetSampleCount()
}

func TestClientStartsOneRefreshPerKey(t *testing.T) {
	server := newHoldableServer(t)
	client := NewClient(server.URL)
	ctx := context.Background()

	t.Run("concurrent first queries share the first answer", func(t *testing.T) {
		release := server.hold(t)
		var queries sync.WaitGroup
		results := make([]bool, 8)
		for i := range results {
			queries.Go(func() { results[i] = client.IsEnabled(ctx, LogsDataplane) })
		}
		require.Eventually(t, func() bool { return server.requests.Load() == 1 }, time.Second, time.Millisecond)
		release()
		queries.Wait()
		require.Equal(t, []bool{true, true, true, true, true, true, true, true}, results)
		require.Equal(t, int64(1), server.requests.Load())
	})

	t.Run("the expired answer while its refresh waits", func(t *testing.T) {
		release := server.hold(t)
		expireEntries(client)
		for range 8 {
			require.True(t, client.IsEnabled(ctx, LogsDataplane))
		}
		require.True(t, refreshInFlight(ctx, client, LogsDataplane), "the queries returned before the refresh finished")
		release()
		client.refreshes.Wait()
		require.Equal(t, int64(2), server.requests.Load())
	})
}
