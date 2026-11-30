package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type HealthCollector struct{}

func NewHealthCollector() *HealthCollector { return &HealthCollector{} }

func (hc *HealthCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.service.status", Value: "running"},
		{Key: "goglobal.service.uptime_seconds", Value: "3600"},
		{Key: "goglobal.service.restart_total", Value: "1"},
		{Key: "goglobal.service.crash_total", Value: "0"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
