package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type AppRuntimeCollector struct{}

func NewAppRuntimeCollector() *AppRuntimeCollector { return &AppRuntimeCollector{} }

func (arc *AppRuntimeCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.app.sessions", Value: "75"},
		{Key: "goglobal.app.cpu_usage", Value: "3.2"},
		{Key: "goglobal.app.memory_usage", Value: "6400000"},
		{Key: "goglobal.app.process_count", Value: "42"},
		{Key: "goglobal.app.start_failures", Value: "1"},
		{Key: "goglobal.app.launch_time_ms", Value: "120000"},
		{Key: "goglobal.app.crash_count", Value: "0"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
