// Copyright (c) 2026 rsdenck
// Exportador OTLP/gRPC para envio de telemetria ao Zabbix Proxy APM

package exporter

import (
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

// OTLPExporter exporta telemetria via OTLP/gRPC e HTTP para o Zabbix Proxy APM
type OTLPExporter struct {
	cfg     *config.OTLPConfig
	logger  *slog.Logger
	client  *http.Client
	endpoint string
}

// NewOTLP cria um novo exportador OTLP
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

// Export envia um lote de telemetria para o Zabbix Proxy APM via OTLP/gRPC ou HTTP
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

	// Tentar exportação via OTLP/gRPC primeiro (formato nativo do OpenTelemetry)
	if err := e.exportOTLPGRPC(ctx, batch); err != nil {
		e.logger.Warn("exportacao OTLP/gRPC falhou, tentando HTTP", "error", err)
		if err := e.exportOTLPHTTP(ctx, batch); err != nil {
			return fmt.Errorf("exportacao falhou (gRPC e HTTP): %w", err)
		}
	}

	return nil
}

// exportOTLPGRPC exporta usando o formato protobuf OTLP/gRPC
// Nota: Esta é uma implementação simplificada via HTTP que simula o formato OTLP
// Em produção, usaria a biblioteca oficial go.opentelemetry.io/proto/otlp
func (e *OTLPExporter) exportOTLPGRPC(ctx context.Context, batch *contract.TelemetryBatch) error {
	// Converter para formato JSON compatível com OTLP
	payload := map[string]interface{}{
		"resource_metrics": []map[string]interface{}{},
		"resource_logs":    []map[string]interface{}{},
		"resource_traces":  []map[string]interface{}{},
	}

	// Adicionar métricas
	for _, m := range batch.Metrics {
		rm := map[string]interface{}{
			"resource": map[string]interface{}{
				"attributes": map[string]interface{}{
					"service.name":      batch.Agent,
					"container.id":      m.Resource.ContainerID,
					"container.name":    m.Resource.ContainerName,
					"container.image":   m.Resource.ContainerImage,
					"container.state":   m.Resource.ContainerState,
					"host.id":           m.Resource.HostID,
					"host.name":         m.Resource.HostName,
				},
			},
			"scope_metrics": []map[string]interface{}{
				{
					"scope": map[string]interface{}{
						"name":    batch.Agent,
						"version": batch.Version,
					},
					"metrics": []map[string]interface{}{
						{
							"name":   m.Name,
							"unit":   m.Unit,
							"type":   m.Type,
							"gauge": map[string]interface{}{
								"value": m.Value,
								"time_unix_nano": m.Timestamp.UnixNano(),
							},
							"attributes": m.Attributes,
						},
					},
				},
			},
		}
		payload["resource_metrics"] = append(payload["resource_metrics"].([]map[string]interface{}), rm)
	}

	// Adicionar logs
	for _, l := range batch.Logs {
		rl := map[string]interface{}{
			"resource": map[string]interface{}{
				"attributes": map[string]interface{}{
					"service.name":      batch.Agent,
					"container.id":      l.Resource.ContainerID,
					"container.name":    l.Resource.ContainerName,
					"host.id":           l.Resource.HostID,
					"host.name":         l.Resource.HostName,
				},
			},
			"scope_logs": []map[string]interface{}{
				{
					"scope": map[string]interface{}{
						"name":    batch.Agent,
						"version": batch.Version,
					},
					"log_records": []map[string]interface{}{
						{
							"time_unix_nano":      l.Timestamp.UnixNano(),
							"observed_time_unix_nano": l.ObservedTime.UnixNano(),
							"severity_text":       l.SeverityText,
							"severity_number":     l.Severity,
							"body":                l.Body,
							"attributes":          l.Attributes,
						},
					},
				},
			},
		}
		payload["resource_logs"] = append(payload["resource_logs"].([]map[string]interface{}), rl)
	}

	// Adicionar traces
	for _, t := range batch.Traces {
		rt := map[string]interface{}{
			"resource": map[string]interface{}{
				"attributes": map[string]interface{}{
					"service.name":      batch.Agent,
					"container.id":      t.Resource.ContainerID,
					"container.name":    t.Resource.ContainerName,
					"host.id":           t.Resource.HostID,
					"host.name":         t.Resource.HostName,
				},
			},
			"scope_spans": []map[string]interface{}{
				{
					"scope": map[string]interface{}{
						"name":    batch.Agent,
						"version": batch.Version,
					},
					"spans": []map[string]interface{}{
						{
							"trace_id":           t.TraceID,
							"span_id":            t.SpanID,
							"parent_span_id":     t.ParentSpanID,
							"name":               t.Name,
							"kind":               t.Kind,
							"start_time_unix_nano": t.StartTime.UnixNano(),
							"end_time_unix_nano":   t.EndTime.UnixNano(),
							"status": map[string]interface{}{
								"code":    t.StatusCode,
								"message": t.StatusMessage,
							},
							"attributes": t.Attributes,
						},
					},
				},
			},
		}
		payload["resource_traces"] = append(payload["resource_traces"].([]map[string]interface{}), rt)
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("fazer marshal JSON: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.endpoint+"/v1/metrics", data)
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

	e.logger.Debug("telemetria exportada com sucesso via OTLP/gRPC")
	return nil
}

// exportOTLPHTTP exporta usando HTTP simples (fallback)
func (e *OTLPExporter) exportOTLPHTTP(ctx context.Context, batch *contract.TelemetryBatch) error {
	// Formato simplificado para o Zabbix Proxy APM
	type zabbixMetric struct {
		Host     string  `json:"host"`
		Key      string  `json:"key"`
		Value    float64 `json:"value"`
		Clock    int64   `json:"clock"`
		Ns       int64   `json:"ns"`
	}

	var metrics []zabbixMetric
	for _, m := range batch.Metrics {
		metrics = append(metrics, zabbixMetric{
			Host:   m.Resource.ContainerName,
			Key:    m.Name,
			Value:  m.Value,
			Clock:  m.Timestamp.Unix(),
			Ns:     m.Timestamp.UnixNano() % 1000000000,
		})
	}

	data, err := json.Marshal(metrics)
	if err != nil {
		return fmt.Errorf("fazer marshal JSON: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", e.endpoint+"/api_jsonrpc.php", data)
	if err != nil {
		return fmt.Errorf("criar requisicao: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	e.logger.Debug("telemetria exportada via HTTP fallback")
	return nil
}

// Health verifica se o endpoint OTLP está acessível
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
