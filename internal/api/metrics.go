package api

import (
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// Metrics — метрики spider-go.
type Metrics struct {
	JobsTotal      *prometheus.CounterVec
	ErrorsTotal    *prometheus.CounterVec
	ItemsTotal     *prometheus.CounterVec
	ParseDuration  *prometheus.HistogramVec
	QueueDepth     prometheus.Gauge
}

// NewMetrics регистрирует метрики в registry (nil — default).
func NewMetrics(reg prometheus.Registerer) *Metrics {
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}
	return &Metrics{
		JobsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "spider_jobs_total",
			Help: "Total number of processed jobs by source and status.",
		}, []string{"source", "status"}),
		ErrorsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "spider_parse_errors_total",
			Help: "Total number of parse errors by source.",
		}, []string{"source"}),
		ItemsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "spider_items_total",
			Help: "Total number of parsed items by source and type.",
		}, []string{"source", "type"}),
		ParseDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "spider_parse_duration_seconds",
			Help:    "Parse duration in seconds by source.",
			Buckets: prometheus.ExponentialBuckets(0.01, 2, 12),
		}, []string{"source"}),
		QueueDepth: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "spider_queue_depth",
			Help: "Current number of jobs in the queue.",
		}),
	}
}

// Register регистрирует все метрики.
func (m *Metrics) Register(reg prometheus.Registerer) {
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}
	reg.MustRegister(m.JobsTotal, m.ErrorsTotal, m.ItemsTotal, m.ParseDuration, m.QueueDepth)
}

// Handler — HTTP-обработчик /metrics для данного registry.
func (m *Metrics) HandlerFor(reg prometheus.Gatherer) http.Handler {
	return promhttp.HandlerFor(reg, promhttp.HandlerOpts{})
}
