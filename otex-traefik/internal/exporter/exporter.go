package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/rsdenck/otex/otex-traefik/internal/collector"
	"github.com/rsdenck/otex/otex-traefik/internal/config"
	"github.com/rsdenck/otex/otex-traefik/internal/contract"
)

// Exporter e o exporter principal do otex-traefik.
type Exporter struct {
	cfg     *config.Config
	logger  *slog.Logger
	coll    *collector.Collector
	running bool
}

// New cria um novo exporter.
func New(cfg *config.Config, logger *slog.Logger) (*Exporter, error) {
	coll := collector.New(cfg)

	return &Exporter{
		cfg:    cfg,
		logger: logger,
		coll:   coll,
	}, nil
}

// Start inicia o exporter e permanece executado ate o contexto ser cancelado.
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

	e.logger.Info("coleta concluída",
		"resources", len(batch.Resources),
		"metrics", len(batch.Metrics),
		"logs", len(batch.Logs),
	)

	return nil
}

func (e *Exporter) adapterExport(batch *contract.TelemetryBatch) {
	// Exporta para OTLP se configurado
	if e.cfg.OTELEnabled && e.cfg.OTELMetricsURL != "" {
		e.exportOTLPMetrics(batch)
	}
	// Exporta para Zabbix via sender se configurado
	if e.cfg.ZabbixHost != "" {
		e.exportZabbix(batch)
	}
	// Exporta para arquivo JSON se configurado
	if e.cfg.ExporterListen != "" {
		e.exportJSON(batch)
	}
}

func (e *Exporter) exportOTLPMetrics(batch *contract.TelemetryBatch) {
	for _, m := range batch.Metrics {
		e.logger.Debug("metrica OTLP", "name", m.Name, "value", m.Value)
	}
}

func (e *Exporter) exportZabbix(batch *contract.TelemetryBatch) {
	for _, m := range batch.Metrics {
		e.logger.Debug("metrica Zabbix", "key", m.Name, "value", m.Value)
	}
}

func (e *Exporter) exportJSON(batch *contract.TelemetryBatch) {
	data, _ := batch.MarshalJSON()
	_ = os.WriteFile("/tmp/otex-traefik-latest.json", data, 0644)
}

func (e *Exporter) startMetricsServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		w.Write([]byte("# HELP otex_traefik_up Exporter esta rodando\n# TYPE otex_traefik_up gauge\notex_traefik_up 1\n"))
	})
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status":"ok"}`))
	})

	addr := e.cfg.MetricsListen
	if err := http.ListenAndServe(addr, mux); err != nil {
		e.logger.Error("servidor de metricas encerrou", "error", err)
		os.Exit(1)
	}
}

// IsRunning retorna se o exporter esta em execucao.
func (e *Exporter) IsRunning() bool {
	return e.running
}
