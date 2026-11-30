// Package exporter wires otex-linux to the shared OTEX Go SDK adapters.
package exporter

import (
	"context"
	"log/slog"

	sdkconfig "github.com/rsdenck/otex/sdk/go/config"
	sdkexporter "github.com/rsdenck/otex/sdk/go/exporter"
)

// Exporter is the common interface implemented by every SDK adapter.
type Exporter = sdkexporter.Exporter

func Build(cfg sdkconfig.ExportersConfig, logger *slog.Logger) ([]Exporter, error) {
	return sdkexporter.Build(cfg, logger)
}

func StartAll(ctx context.Context, exporters []Exporter) error {
	return sdkexporter.StartAll(ctx, exporters)
}

func CloseAll(exporters []Exporter) error {
	return sdkexporter.CloseAll(exporters)
}
