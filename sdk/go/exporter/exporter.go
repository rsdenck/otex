// Package exporter contains backend-neutral output adapters. Each adapter
// consumes the shared contract and fans out to OTLP-capable backends,
// Prometheus, Zabbix APM or plain HTTP/JSON without changing collectors.
package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

// Exporter is implemented by every adapter. Export receives *contract.Batch,
// *contract.LogBatch or *contract.TraceBatch; adapters silently ignore signals
// they do not support.
type Exporter interface {
	Name() string
	Start(ctx context.Context) error
	Export(ctx context.Context, signal any) error
	Close() error
}

// Build creates all enabled exporters from configuration.
func Build(cfg config.ExportersConfig, logger *slog.Logger) ([]Exporter, error) {
	if logger == nil {
		logger = slog.Default()
	}
	var out []Exporter
	if cfg.Zabbix.Enabled {
		out = append(out, NewZabbix(cfg.Zabbix, logger))
	}
	if cfg.JSON.Enabled {
		ex, err := NewJSON(cfg.JSON)
		if err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	if cfg.HTTP.Enabled {
		out = append(out, NewHTTP(cfg.HTTP, logger))
	}
	if cfg.Prometheus.Enabled {
		out = append(out, NewPrometheus(cfg.Prometheus, logger))
	}
	if cfg.OTLP.Enabled {
		out = append(out, NewOTLPMetrics(cfg.OTLP, logger))
	}
	if cfg.OTLPLogs.Enabled {
		out = append(out, NewOTLPLogs(cfg.OTLPLogs, logger))
	}
	if cfg.OTLPTraces.Enabled {
		out = append(out, NewOTLPTraces(cfg.OTLPTraces, logger))
	}
	return out, nil
}

// StartAll starts pull-based exporters.
func StartAll(ctx context.Context, exporters []Exporter) error {
	for _, ex := range exporters {
		if err := ex.Start(ctx); err != nil {
			return fmt.Errorf("start exporter %s: %w", ex.Name(), err)
		}
	}
	return nil
}

// CloseAll closes exporters without hiding individual errors.
func CloseAll(exporters []Exporter) error {
	var problems []string
	for _, ex := range exporters {
		if err := ex.Close(); err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", ex.Name(), err))
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s", strings.Join(problems, " | "))
	}
	return nil
}

// ExportAll sends one signal to every adapter, logging but not propagating
// individual adapter failures so one broken backend never stops collection.
func ExportAll(ctx context.Context, exporters []Exporter, signal any, logger *slog.Logger) {
	for _, ex := range exporters {
		if err := ex.Export(ctx, signal); err != nil {
			logger.Error("export failed", "exporter", ex.Name(), "error", err.Error())
			continue
		}
		logger.Debug("export completed", "exporter", ex.Name())
	}
}

// MetricKey maps an observation to a stable backend-neutral item key.
func MetricKey(obs contract.Observation, metric string) string {
	if obs.Entity == "host" {
		return "host." + metric
	}
	if obs.ID == "" {
		return obs.Entity + "." + metric
	}
	return obs.Entity + "." + metric + "[" + sanitizeKey(obs.ID) + "]"
}

// DiscoveryKey returns the key for a discovery list.
func DiscoveryKey(name string) string { return name + ".discovery" }

// DiscoveryToMacros converts neutral discovery keys to prefixed macros. The
// prefix is configurable by the receiving backend.
func DiscoveryToMacros(d contract.Discovery, prefix string) []map[string]string {
	rows := make([]map[string]string, 0, len(d.Data))
	for _, row := range d.Data {
		converted := map[string]string{}
		for key, value := range row {
			converted[prefix+strings.ToUpper(key)+"}"] = value
		}
		rows = append(rows, converted)
	}
	return rows
}

func sanitizeKey(value string) string {
	replacer := strings.NewReplacer("]", "_", "[", "_", "\n", "_", "\r", "_", ",", "_", " ", "_")
	return replacer.Replace(value)
}

// SortedMetricNames returns deterministic metric ordering for adapters/tests.
func SortedMetricNames(obs contract.Observation) []string {
	names := make([]string, 0, len(obs.Metrics))
	for name := range obs.Metrics {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

// BatchOf returns a batch pointer when the signal is a metric batch.
func BatchOf(signal any) (*contract.Batch, bool) {
	batch, ok := signal.(*contract.Batch)
	return batch, ok
}
