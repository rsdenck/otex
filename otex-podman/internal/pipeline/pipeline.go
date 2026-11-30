// Copyright (c) 2026 rsdenck
// Telemetry Pipeline - orquestra o fluxo de telemetria do OTEX

package pipeline

import (
	"context"
	"log/slog"

	"otex-podman/internal/contract"
	"otex-podman/internal/exporter"
)

// Pipeline gerencia o pipeline de telemetria completo
type Pipeline struct {
	exporter *exporter.Exporter
	logger   *slog.Logger
}

// New cria um novo pipeline
func New(exp *exporter.Exporter, logger *slog.Logger) *Pipeline {
	return &Pipeline{
		exporter: exp,
		logger:   logger,
	}
}

// Run executa o pipeline de telemetria
func (p *Pipeline) Run(ctx context.Context) error {
	p.logger.Info("iniciando pipeline de telemetria OTEX")
	return p.exporter.Start(ctx)
}

// ProcessBatch processa um lote de telemetria através do pipeline
func (p *Pipeline) ProcessBatch(ctx context.Context, batch *contract.TelemetryBatch) error {
	p.logger.Debug("processando lote de telemetria",
		"metrics", len(batch.Metrics),
		"logs", len(batch.Logs),
		"traces", len(batch.Traces))

	return p.exporter.otlp.Export(ctx, batch)
}

// Stop para o pipeline
func (p *Pipeline) Stop(ctx context.Context) error {
	p.logger.Info("parando pipeline de telemetria OTEX")
	return p.exporter.Shutdown(ctx)
}
