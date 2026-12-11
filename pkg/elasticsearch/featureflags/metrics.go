package featureflags

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Queries count hit for any cached answer, fresh or expired, and refreshes count
// miss or error, one for each OFREP request.
const (
	outcomeHit   = "hit"
	outcomeMiss  = "miss"
	outcomeError = "error"
)

var (
	evaluationsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Namespace: "grafana",
		Name:      "elasticsearch_plugin_feature_flag_evaluations_total",
		Help:      "Feature flag evaluations by flag and outcome (hit, miss, error)",
	}, []string{"flag", "outcome"})

	// requestDurationSeconds has its top bucket at requestTimeout so a timed-out
	// request is distinguishable from a slow success.
	requestDurationSeconds = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "grafana",
		Name:      "elasticsearch_plugin_feature_flag_request_duration_seconds",
		Help:      "Duration of OFREP feature flag requests in seconds",
		Buckets:   []float64{.0005, .001, .0025, .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5},
	}, []string{"flag"})
)
