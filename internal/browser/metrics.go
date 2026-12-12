package browser

import (
	"github.com/prometheus/client_golang/prometheus"
)

// Metrics — метрики браузера.
type Metrics struct {
	PagesActive *prometheus.GaugeVec
	FetchDuration *prometheus.HistogramVec
	RestartsTotal *prometheus.CounterVec
}

// NewMetrics создаёт метрики браузера (без регистрации).
func NewMetrics() *Metrics {
	return &Metrics{
		PagesActive: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "spider_browser_pages_active",
			Help: "Number of browser pages currently in use.",
		}, []string{"pool"}),
		FetchDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "spider_browser_fetch_duration_seconds",
			Help:    "Browser Fetch duration in seconds.",
			Buckets: prometheus.ExponentialBuckets(0.1, 2, 12),
		}, []string{"url"}),
		RestartsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "spider_browser_restarts_total",
			Help: "Total number of browser restarts.",
		}, []string{"reason"}),
	}
}

// Register регистрирует все метрики в registry (nil — default).
func (m *Metrics) Register(reg prometheus.Registerer) {
	if reg == nil {
		reg = prometheus.DefaultRegisterer
	}
	reg.MustRegister(m.PagesActive, m.FetchDuration, m.RestartsTotal)
}
