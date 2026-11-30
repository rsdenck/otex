package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/rsdenck/otex/otex-springboot/internal/collector"
	"github.com/rsdenck/otex/otex-springboot/internal/config"
	"github.com/rsdenck/otex/otex-springboot/internal/contract"
)

type Exporter struct {
	cfg    *config.Config
	logger *slog.Logger
	coll   *collector.Collector
	running bool
}

func New(cfg *config.Config, logger *slog.Logger) (*Exporter, error) {
	return &Exporter{cfg: cfg, logger: logger, coll: collector.New(cfg)}, nil
}

func (e *Exporter) Start(ctx context.Context) error {
	e.running = true
	defer func() { e.running = false }()

	go e.startMetricsServer()

	ticker := time.NewTicker(time.Duration(e.cfg.ScrapeInterval) * time.Second)
	defer ticker.Stop()

	if err := e.collectAndExport(ctx); err != nil {
		e.logger.Warn("coleta inicial falhou", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			e.logger.Info("contexto cancelado, encerrando exporter")
			return nil
		case <-ticker.C:
			if err := e.collectAndExport(ctx); err != nil {
				e.logger.Warn("coleta falhou", "error", err)
			}
		}
	}
}

func (e *Exporter) collectAndExport(ctx context.Context) error {
	batch, err := e.coll.Coleta(ctx)
	if err != nil {
		return fmt.Errorf("coleta: %w", err)
	}
	e.adapterExport(batch)
	e.logger.Info("coleta concluída", "resources", len(batch.Resources), "metrics", len(batch.Metrics))
	return nil
}

func (e *Exporter) adapterExport(batch *contract.TelemetryBatch) {
	if e.cfg.OTELEnabled && e.cfg.OTELMetricsURL != "" {
		e.exportOTLP(batch)
	}
	if e.cfg.ZabbixHost != "" {
		e.exportZabbix(batch)
	}
}

func (e *Exporter) exportOTLP(batch *contract.TelemetryBatch) {
	for _, m := range batch.Metrics {
		e.logger.Debug("metrica OTLP", "name", m.Name, "value", m.Value)
	}
}

func (e *Exporter) exportZabbix(batch *contract.TelemetryBatch) {
	for _, m := range batch.Metrics {
		e.logger.Debug("metrica Zabbix", "key", m.Name, "value", m.Value)
	}
}

func (e *Exporter) startMetricsServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.Write([]byte("# HELP otex_springboot_up Exporter esta rodando\n# TYPE otex_springboot_up gauge\notex_springboot_up 1\n"))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})
	if err := http.ListenAndServe(e.cfg.MetricsListen, mux); err != nil {
		e.logger.Error("servidor de metricas encerrou", "error", err)
		os.Exit(1)
	}
}

func (e *Exporter) IsRunning() bool { return e.running }
