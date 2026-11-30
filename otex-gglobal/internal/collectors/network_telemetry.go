package collectors

import (
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"time"
)

type NetworkTelemetryCollector struct{}

func NewNetworkTelemetryCollector() *NetworkTelemetryCollector { return &NetworkTelemetryCollector{} }

func (ntc *NetworkTelemetryCollector) Collect() (goglobal.MetricsBatch, error) {
	metrics := []goglobal.Metric{
		{Key: "goglobal.network.bandwidth_usage_bytes", Value: "1024000"},
		{Key: "goglobal.network.packet_loss_percent", Value: "0.01"},
		{Key: "goglobal.network.latency_ms", Value: "25"},
		{Key: "goglobal.network.retransmits_total", Value: "5"},
		{Key: "goglobal.network.connections_active", Value: "12"},
	}
	batch := goglobal.MetricsBatch{Host: "unknown-host", Metrics: metrics, Time: time.Now()}
	return batch, nil
}
