package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"mempalace/internal/domain/game"
	"mempalace/internal/domain/identity"
)

type Metrics struct {
	registry *prometheus.Registry

	httpRequests *prometheus.CounterVec
	httpDuration *prometheus.HistogramVec
	httpInFlight prometheus.Gauge

	roundsCreated *prometheus.CounterVec
	roundChecks   *prometheus.CounterVec
	roundDuration *prometheus.HistogramVec
	roundAccuracy *prometheus.HistogramVec
	authLogins    *prometheus.CounterVec
}

func New() *Metrics {
	m := &Metrics{
		registry: prometheus.NewRegistry(),
		httpRequests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "mempalace",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total number of HTTP requests.",
		}, []string{"method", "route", "status"}),
		httpDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "mempalace",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "HTTP request duration in seconds.",
		}, []string{"method", "route", "status"}),
		httpInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "mempalace",
			Subsystem: "http",
			Name:      "requests_in_flight",
			Help:      "Number of HTTP requests currently being served.",
		}),
		roundsCreated: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "mempalace",
			Name:      "rounds_created_total",
			Help:      "Rounds created, by exercise type.",
		}, []string{"type"}),
		roundChecks: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "mempalace",
			Name:      "round_checks_total",
			Help:      "Completed round checks, by exercise type and result.",
		}, []string{"type", "result"}),
		roundDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "mempalace",
			Name:      "round_check_duration_seconds",
			Help:      "Seconds from round creation to its check.",
			Buckets:   []float64{1, 2, 5, 10, 15, 30, 60, 120, 300},
		}, []string{"type"}),
		roundAccuracy: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Namespace: "mempalace",
			Name:      "round_accuracy_ratio",
			Help:      "Share of correct positions in a checked answer, 0 to 1.",
			Buckets:   prometheus.LinearBuckets(0, 0.1, 11),
		}, []string{"type"}),
		authLogins: prometheus.NewCounterVec(prometheus.CounterOpts{
			Namespace: "mempalace",
			Name:      "auth_logins_total",
			Help:      "Login attempts after the OAuth profile is accepted, by provider and result.",
		}, []string{"provider", "result"}),
	}
	m.registry.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.httpRequests,
		m.httpDuration,
		m.httpInFlight,
		m.roundsCreated,
		m.roundChecks,
		m.roundDuration,
		m.roundAccuracy,
		m.authLogins,
	)
	return m
}

func (m *Metrics) Handler() http.Handler {
	return promhttp.HandlerFor(m.registry, promhttp.HandlerOpts{EnableOpenMetrics: true})
}

func (m *Metrics) RequestStarted() {
	m.httpInFlight.Inc()
}

func (m *Metrics) RequestFinished(method, route, status string, seconds float64) {
	m.httpRequests.WithLabelValues(method, route, status).Inc()
	m.httpDuration.WithLabelValues(method, route, status).Observe(seconds)
	m.httpInFlight.Dec()
}

func (m *Metrics) RoundCreated(typ game.Type) {
	m.roundsCreated.WithLabelValues(string(typ)).Inc()
}

func (m *Metrics) RoundChecked(typ game.Type, success bool, seconds, accuracy float64) {
	result := "failure"
	if success {
		result = "success"
	}
	m.roundChecks.WithLabelValues(string(typ), result).Inc()
	m.roundDuration.WithLabelValues(string(typ)).Observe(seconds)
	m.roundAccuracy.WithLabelValues(string(typ)).Observe(accuracy)
}

func (m *Metrics) LoginAttempt(provider identity.Provider, success bool) {
	label := string(provider)
	if provider.Validate() != nil {
		label = "unknown"
	}
	result := "failure"
	if success {
		result = "success"
	}
	m.authLogins.WithLabelValues(label, result).Inc()
}
