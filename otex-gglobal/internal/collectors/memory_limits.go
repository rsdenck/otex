package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type MemoryLimitsCollector struct{}

func NewMemoryLimitsCollector() *MemoryLimitsCollector { return &MemoryLimitsCollector{} }

func (ml *MemoryLimitsCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.host.min_physical_memory", Value: "2147483648"},
		{Key: "goglobal.host.min_virtual_memory", Value: "4294967296"},
		{Key: "goglobal.host.physical_memory_available", Value: "128000000"},
		{Key: "goglobal.host.virtual_memory_available", Value: "256000000"},
		{Key: "goglobal.host.memory_pressure_percent", Value: "12.5"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
