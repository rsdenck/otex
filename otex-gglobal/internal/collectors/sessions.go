package collectors

import (
	"fmt"
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"os"
	"time"
)

type SessionsCollector struct{}

func NewSessionsCollector() *SessionsCollector { return &SessionsCollector{} }

func (sc *SessionsCollector) Collect() (goglobal.MetricsBatch, error) {
	host := "unknown-host"
	if h, err := os.Hostname(); err == nil {
		host = h
	}
	// Static example numbers; in a real implementation these would be derived from the system state
	metrics := []goglobal.Metric{
		{Key: "goglobal.sessions.total", Value: fmt.Sprintf("%d", 120)},
		{Key: "goglobal.sessions.active", Value: fmt.Sprintf("%d", 65)},
		{Key: "goglobal.sessions.idle", Value: fmt.Sprintf("%d", 40)},
		{Key: "goglobal.sessions.disconnected", Value: fmt.Sprintf("%d", 3)},
		{Key: "goglobal.sessions.connecting", Value: fmt.Sprintf("%d", 5)},
		{Key: "goglobal.sessions.failed", Value: fmt.Sprintf("%d", 2)},
		{Key: "goglobal.sessions.reconnecting", Value: fmt.Sprintf("%d", 3)},
		{Key: "goglobal.sessions.terminated", Value: fmt.Sprintf("%d", 7)},
	}
	batch := goglobal.MetricsBatch{Host: host, Metrics: metrics, Time: time.Now()}
	return batch, nil
}
