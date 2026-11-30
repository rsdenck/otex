package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type UserSessionsCollector struct{}

func NewUserSessionsCollector() *UserSessionsCollector { return &UserSessionsCollector{} }

func (usc *UserSessionsCollector) Collect() (goglobal.MetricsBatch, error) {
	host := "unknown-host"
	// Sample metrics for per-user user sessions analytics
	metrics := []goglobal.Metric{
		{Key: "goglobal.user.sessions", Value: "250"},
		{Key: "goglobal.user.cpu_usage", Value: "1.8"},
		{Key: "goglobal.user.memory_usage", Value: "2048000"},
		{Key: "goglobal.user.network_usage", Value: "102400"},
		{Key: "goglobal.user.session_duration_seconds", Value: "3600"},
		{Key: "goglobal.user.input_latency_ms", Value: "12"},
		{Key: "goglobal.user.bandwidth_bytes", Value: "512000"},
	}
	batch := goglobal.MetricsBatch{Host: host, Metrics: metrics, Time: time.Now()}
	return batch, nil
}
