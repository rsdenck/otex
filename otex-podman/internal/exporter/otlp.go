// Copyright (c) 2026 rsdenck
// Exportador OTLP via HTTP JSON para envio de telemetria ao Zabbix Proxy APM

package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/config"
)

// OTLPExporter exporta telemetria via OTLP/HTTP JSON para o Zabbix Proxy APM
type OTLPExporter struct {
	cfg      *config.OTLPConfig
	logger   *slog.Logger
	client   *http.Client
	endpoint string
}

// NewOTLP cria um novo exportador OTLP/HTTP
func NewOTLP(cfg *config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	return &OTLPExporter{
		cfg:      cfg,
		logger:   logger,
		endpoint: cfg.Endpoint,
		client: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
	}
}

// Export envia um lote de telemetria para o Zabbix Proxy APM via OTLP/HTTP JSON
func (e *OTLPExporter) Export(ctx context.Context, batch *contract.TelemetryBatch) error {
	if !e.cfg.Enabled {
		e.logger.Debug("exportador OTLP desabilitado")
		return nil
	}

	if len(batch.Metrics) == 0 && len(batch.Logs) == 0 && len(batch.Traces) == 0 {
		e.logger.Debug("nenhuma telemetria para exportar")
		return nil
	}

	e.logger.Info("exportando telemetria OTLP",
		"metrics", len(batch.Metrics),
		"logs", len(batch.Logs),
		"traces", len(batch.Traces),
		"endpoint", e.endpoint)

	// Exportar métricas
	if len(batch.Metrics) > 0 {
		if err := e.exportMetrics(ctx, batch.Metrics); err != nil {
			return fmt.Errorf("falha ao exportar metricas: %w", err)
		}
	}

	// Exportar logs
	if len(batch.Logs) > 0 {
		if err := e.exportLogs(ctx, batch.Logs); err != nil {
			return fmt.Errorf("falha ao exportar logs: %w", err)
		}
	}

	// Exportar traces
	if len(batch.Traces) > 0 {
		if err := e.exportTraces(ctx, batch.Traces); err != nil {
			return fmt.Errorf("falha ao exportar traces: %w", err)
		}
	}

	return nil
}

// exportMetrics envia métricas para o Zabbix Proxy APM
func (e *OTLPExporter) exportMetrics(ctx context.Context, metrics []contract.Metric) error {
	type zabbixMetric struct {
		Host     string  `json:"host"`
		Key      string  `json:"key"`
		Value    float64 `json:"value"`
		Clock    int64   `json:"clock"`
		Ns       int64   `json:"ns"`
	}

	var payload []zabbixMetric
	for _, m := range metrics {
		payload = append(payload, zabbixMetric{
			Host:   m.Resource.ContainerName,
			Key:    m.Name,
			Value:  m.Value,
			Clock:  m.Timestamp.Unix(),
			Ns:     m.Timestamp.UnixNano() % 1000000000,
		})
	}

	return e.sendToZabbix(ctx, payload)
}

// exportLogs envia logs para o Zabbix Proxy APM
func (e *OTLPExporter) exportLogs(ctx context.Context, logs []contract.Log) error {
	type zabbixLog struct {
		Host         string  `json:"host"`
		Key          string  `json:"key"`
		Value        string  `json:"value"`
		Clock        int64   `json:"clock"`
		Ns           int64   `json:"ns"`
		Severity     string  `json:"severity"`
		SeverityText string  `json:"severity_text"`
	}

	var payload []zabbixLog
	for _, l := range logs {
		payload = append(payload, zabbixLog{
			Host:         l.Resource.ContainerName,
			Key:          "container.log",
			Value:        l.Body,
			Clock:        l.Timestamp.Unix(),
			Ns:           l.Timestamp.UnixNano() % 1000000000,
			Severity:     l.SeverityText,
			SeverityText: l.SeverityText,
		})
	}

	return e.sendToZabbix(ctx, payload)
}

// exportTraces envia traces para o Zabbix Proxy APM
func (e *OTLPExporter) exportTraces(ctx context.Context, traces []contract.TraceSpan) error {
	type zabbixTrace struct {
		Host       string  `json:"host"`
		Key        string  `json:"key"`
		Value      string  `json:"value"`
		Clock      int64   `json:"clock"`
		TraceID    string  `json:"trace_id"`
		SpanID     string  `json:"span_id"`
		ParentID   string  `json:"parent_id"`
		SpanName   string  `json:"span_name"`
		StatusCode string  `json:"status_code"`
	}

	var payload []zabbixTrace
	for _, t := range traces {
		payload = append(payload, zabbixTrace{
			Host:       t.Resource.ContainerName,
			Key:        "container.trace",
			Value:      t.Name,
			Clock:      t.StartTime.Unix(),
			TraceID:    t.TraceID,
			SpanID:     t.SpanID,
			ParentID:   t.ParentSpanID,
			SpanName:   t.Name,
			StatusCode: t.StatusCode,
		})
	}

	return e.sendToZabbix(ctx, payload)
}

// sendToZabbix envia dados para o Zabbix Proxy APM via HTTP JSON
func (e *OTLPExporter) sendToZabbix(ctx context.Context, payload interface{}) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("fazer marshal JSON: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.endpoint+"/api_jsonrpc.php", bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("criar requisicao: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	e.logger.Debug("telemetria exportada com sucesso via OTLP/HTTP")
	return nil
}

// Health verifica se o endpoint está acessível
func (e *OTLPExporter) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", e.endpoint+"/health", nil)
	if err != nil {
		return err
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erro HTTP %d", resp.StatusCode)
	}
	return nil
}
