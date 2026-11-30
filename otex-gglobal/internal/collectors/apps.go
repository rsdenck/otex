package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type AppsCollector struct{}

func NewAppsCollector() *AppsCollector { return &AppsCollector{} }

func (ac *AppsCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.apps.published_total", Value: "50"},
		{Key: "goglobal.apps.active_sessions", Value: "12"},
		{Key: "goglobal.apps.launch_success_total", Value: "48"},
		{Key: "goglobal.apps.launch_failure_total", Value: "2"},
		{Key: "goglobal.apps.disabled_total", Value: "1"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	// set hostname if possible
	return batch, nil
}
