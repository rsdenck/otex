// Package exporter wires the Proxmox Backup Server module to the shared OTEX
// Go SDK adapters. Telemetry backends are selected by configuration, never
// hardcoded.
package exporter

import (
	"context"
	"log/slog"

	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
	sdkexporter "github.com/rsdenck/otex/sdk/go/exporter"
)

// Exporter is the common interface implemented by every SDK adapter.
type Exporter = sdkexporter.Exporter

// Build creates all enabled exporters from module configuration.
func Build(cfg config.Config, logger *slog.Logger) ([]Exporter, error) {
	return sdkexporter.Build(cfg.Exporters, logger)
}

// StartAll starts pull-based adapters.
func StartAll(ctx context.Context, exporters []Exporter) error {
	return sdkexporter.StartAll(ctx, exporters)
}

// CloseAll closes every adapter.
func CloseAll(exporters []Exporter) error {
	return sdkexporter.CloseAll(exporters)
}
