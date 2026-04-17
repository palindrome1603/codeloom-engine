package metrics

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics holds all application metrics
type Metrics struct {
	RequestsTotal   *prometheus.CounterVec
	RequestDuration *prometheus.HistogramVec
	ActiveUsers     prometheus.Gauge
	ContainerCount  prometheus.Gauge
	ErrorRate       *prometheus.CounterVec
	ToolExecutions  *prometheus.CounterVec
	DBQueryDuration *prometheus.HistogramVec
}

// New creates a new metrics collector
func New() *Metrics {
	m := &Metrics{
		RequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "opencode_requests_total",
				Help: "Total number of requests",
			},
			[]string{"method", "endpoint", "status"},
		),
		RequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "opencode_request_duration_seconds",
				Help:    "Request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "endpoint"},
		),
		ActiveUsers: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "opencode_active_users",
				Help: "Number of active users",
			},
		),
		ContainerCount: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "opencode_containers_total",
				Help: "Number of running containers",
			},
		),
		ErrorRate: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "opencode_errors_total",
				Help: "Total number of errors",
			},
			[]string{"type", "component"},
		),
		ToolExecutions: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "opencode_tool_executions_total",
				Help: "Total number of tool executions",
			},
			[]string{"tool", "status"},
		),
		DBQueryDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "opencode_db_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"operation"},
		),
	}

	// Register all metrics
	prometheus.MustRegister(
		m.RequestsTotal,
		m.RequestDuration,
		m.ActiveUsers,
		m.ContainerCount,
		m.ErrorRate,
		m.ToolExecutions,
		m.DBQueryDuration,
	)

	return m
}

// Handler returns the Prometheus metrics HTTP handler
func (m *Metrics) Handler() http.Handler {
	return promhttp.Handler()
}

// RecordRequest records a request metric
func (m *Metrics) RecordRequest(method, endpoint, status string, duration float64) {
	m.RequestsTotal.WithLabelValues(method, endpoint, status).Inc()
	m.RequestDuration.WithLabelValues(method, endpoint).Observe(duration)
}

// RecordError records an error metric
func (m *Metrics) RecordError(errorType, component string) {
	m.ErrorRate.WithLabelValues(errorType, component).Inc()
}

// RecordToolExecution records a tool execution metric
func (m *Metrics) RecordToolExecution(tool, status string) {
	m.ToolExecutions.WithLabelValues(tool, status).Inc()
}

// RecordDBQuery records a database query metric
func (m *Metrics) RecordDBQuery(operation string, duration float64) {
	m.DBQueryDuration.WithLabelValues(operation).Observe(duration)
}

// SetActiveUsers sets the active users gauge
func (m *Metrics) SetActiveUsers(count float64) {
	m.ActiveUsers.Set(count)
}

// SetContainerCount sets the container count gauge
func (m *Metrics) SetContainerCount(count float64) {
	m.ContainerCount.Set(count)
}
