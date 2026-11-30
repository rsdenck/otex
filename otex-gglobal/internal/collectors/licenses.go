package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type LicensesCollector struct{}

func NewLicensesCollector() *LicensesCollector { return &LicensesCollector{} }

func (lc *LicensesCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.license.total", Value: "1000"},
		{Key: "goglobal.license.used", Value: "320"},
		{Key: "goglobal.license.available", Value: "680"},
		{Key: "goglobal.license.utilization_percent", Value: "32.0"},
		{Key: "goglobal.license.expiration_days", Value: "365"},
		{Key: "goglobal.license.type", Value: "enterprise"},
		{Key: "goglobal.license.version", Value: "1.2.3"},
	}
	// Licensing host metrics
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.license.host_limit", Value: "50"})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.license.host_usage", Value: "20"})
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
