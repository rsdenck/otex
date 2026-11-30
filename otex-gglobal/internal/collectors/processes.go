package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type ProcessesCollector struct{}

func NewProcessesCollector() *ProcessesCollector { return &ProcessesCollector{} }

func (pc *ProcessesCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.processes.total", Value: "500"},
		{Key: "goglobal.process.cpu_usage", Value: "2.5"},
		{Key: "goglobal.process.memory_usage", Value: "12800000"},
		{Key: "goglobal.process.io_read_bytes", Value: "1234567"},
		{Key: "goglobal.process.io_write_bytes", Value: "7654321"},
		{Key: "goglobal.process.start_time", Value: "1700000000"},
		{Key: "goglobal.process.crash_total", Value: "0"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
