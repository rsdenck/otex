// Package exporter contains independent output adapters. Instrumentation never
// depends on a specific backend: each adapter consumes the same contract.Batch.
package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"sort"
	"strings"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

// Exporter is the common interface implemented by every adapter.
type Exporter interface {
	Name() string
	// Start is used by pull-based adapters such as Prometheus. Push adapters
	// return immediately.
	Start(ctx context.Context) error
	Export(ctx context.Context, batch contract.Batch) error
	Close() error
}

// Build creates all enabled exporters from configuration.
func Build(cfg config.Config, logger *slog.Logger) ([]Exporter, error) {
	if logger == nil {
		logger = slog.Default()
	}
	var out []Exporter
	if cfg.Exporters.Zabbix.Enabled {
		out = append(out, NewZabbix(cfg.Exporters.Zabbix, logger))
	}
	if cfg.Exporters.JSON.Enabled {
		ex, err := NewJSON(cfg.Exporters.JSON)
		if err != nil {
			return nil, err
		}
		out = append(out, ex)
	}
	if cfg.Exporters.HTTP.Enabled {
		out = append(out, NewHTTP(cfg.Exporters.HTTP, logger))
	}
	if cfg.Exporters.Prometheus.Enabled {
		out = append(out, NewPrometheus(cfg.Exporters.Prometheus, logger))
	}
	if cfg.Exporters.OTLP.Enabled {
		out = append(out, NewOTLP(cfg.Exporters.OTLP, logger))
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

// CloseAll closes all exporters, reporting but not hiding individual errors.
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

// ZabbixKey maps a contract observation to a stable Zabbix trapper key.
// Only identifiers are placed in the key; high-cardinality attributes stay in
// labels for exporters that support them.
func ZabbixKey(obs contract.Observation, metric string) string {
	if obs.Entity == "host" {
		return "podman.host." + metric
	}
	if obs.ID == "" {
		return "podman." + obs.Entity + "." + metric
	}
	return "podman." + obs.Entity + "." + metric + "[" + sanitizeKey(obs.ID) + "]"
}

// ZabbixDiscoveryKey returns the trapper key for an LLD row.
func ZabbixDiscoveryKey(name string) string {
	return "podman." + name + ".discovery"
}

// DiscoveryToZabbix converts neutral discovery keys to Zabbix LLD macros.
func DiscoveryToZabbix(d contract.Discovery) []map[string]string {
	rows := make([]map[string]string, 0, len(d.Data))
	for _, row := range d.Data {
		converted := map[string]string{}
		for key, value := range row {
			converted["{#PODMAN."+strings.ToUpper(key)+"}"] = value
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
