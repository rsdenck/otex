package exporter

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

type otlpSignal string

const (
	otlpMetrics otlpSignal = "metrics"
	otlpLogs    otlpSignal = "logs"
	otlpTraces  otlpSignal = "traces"
)

// OTLPExporter sends one OTLP/HTTP JSON signal. It works with any receiver that
// implements OTLP, including telemetry gateways and APM backends.
type OTLPExporter struct {
	signal   otlpSignal
	endpoint string
	headers  map[string]string
	client   *http.Client
	logger   *slog.Logger
}

// NewOTLPMetrics creates an OTLP metrics exporter.
func NewOTLPMetrics(cfg config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	return newOTLP(otlpMetrics, cfg, logger)
}

// NewOTLPLogs creates an OTLP logs exporter.
func NewOTLPLogs(cfg config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	return newOTLP(otlpLogs, cfg, logger)
}

// NewOTLPTraces creates an OTLP traces exporter.
func NewOTLPTraces(cfg config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	return newOTLP(otlpTraces, cfg, logger)
}

func newOTLP(signal otlpSignal, cfg config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &OTLPExporter{
		signal: signal, endpoint: endpointFor(string(signal), cfg.Endpoint),
		headers: cfg.Headers, client: &http.Client{Timeout: 20 * time.Second}, logger: logger,
	}
}

func endpointFor(signal, endpoint string) string {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return ""
	}
	if strings.HasSuffix(endpoint, "/v1/"+signal) {
		return endpoint
	}
	return strings.TrimSuffix(endpoint, "/") + "/v1/" + signal
}

func (e *OTLPExporter) Name() string { return "otlp_" + string(e.signal) }

func (e *OTLPExporter) Start(context.Context) error { return nil }

func (e *OTLPExporter) Export(ctx context.Context, signal any) error {
	var payload any
	switch e.signal {
	case otlpMetrics:
		batch, ok := signal.(*contract.Batch)
		if !ok || batch == nil {
			return nil
		}
		payload = metricsPayload(batch)
	case otlpLogs:
		records := logRecords(signal)
		if len(records) == 0 {
			return nil
		}
		source, version, timestamp := signalMeta(signal)
		payload = logsPayload(source, version, timestamp, records)
	case otlpTraces:
		spans := traceSpans(signal)
		if len(spans) == 0 {
			return nil
		}
		source, version, timestamp := signalMeta(signal)
		payload = tracesPayload(source, version, timestamp, spans)
	}
	return e.post(ctx, payload)
}

func (e *OTLPExporter) post(ctx context.Context, payload any) error {
	if e.endpoint == "" {
		return fmt.Errorf("otlp %s endpoint is empty", e.signal)
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal otlp %s: %w", e.signal, err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create otlp %s request: %w", e.signal, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "otex-sdk-go/"+contract.Version)
	for key, value := range e.headers {
		req.Header.Set(key, value)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("post otlp %s to %s: %w", e.signal, e.endpoint, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("otlp %s returned %s", e.signal, strings.TrimSpace(resp.Status))
	}
	e.logger.Debug("otlp signal sent", "signal", e.signal, "status", resp.StatusCode)
	return nil
}

func metricsPayload(batch *contract.Batch) map[string]any {
	metrics := make([]any, 0)
	for _, obs := range batch.SortedObservations() {
		for _, name := range SortedMetricNames(obs) {
			metric := obs.Metrics[name]
			value, ok := contract.Float(metric.Value)
			if !ok {
				continue
			}
			point := map[string]any{
				"attributes":   otlpAttributes(obs.Labels, "entity", obs.Entity, "id", obs.ID),
				"timeUnixNano": fmt.Sprintf("%d", obs.TimestampNS),
			}
			var data map[string]any
			switch metric.Type {
			case contract.TypeCounter:
				data = map[string]any{
					"dataPoints":             []any{point},
					"isMonotonic":            true,
					"aggregationTemporality": "AGGREGATION_TEMPORALITY_CUMULATIVE",
				}
				point["asDouble"] = value
			default:
				point["asDouble"] = value
				data = map[string]any{"dataPoints": []any{point}}
			}
			entry := map[string]any{"name": name, "unit": metric.Unit}
			if metric.Type == contract.TypeCounter {
				entry["sum"] = data
			} else {
				entry["gauge"] = data
			}
			metrics = append(metrics, entry)
		}
	}
	return map[string]any{
		"resourceMetrics": []any{resourceMetrics(batch.Source, batch.ContractVersion, metrics)},
	}
}

func logsPayload(source, version string, timestamp int64, records []contract.LogRecord) map[string]any {
	encoded := make([]any, 0, len(records))
	for _, record := range records {
		severityNumber := "SEVERITY_NUMBER_INFO"
		switch {
		case record.SeverityNumber >= 17:
			severityNumber = "SEVERITY_NUMBER_FATAL"
		case record.SeverityNumber >= 13:
			severityNumber = "SEVERITY_NUMBER_ERROR"
		case record.SeverityNumber >= 9:
			severityNumber = "SEVERITY_NUMBER_WARN"
		case record.SeverityNumber >= 5:
			severityNumber = "SEVERITY_NUMBER_INFO"
		default:
			severityNumber = "SEVERITY_NUMBER_DEBUG"
		}
		encoded = append(encoded, map[string]any{
			"timeUnixNano":         fmt.Sprintf("%d", record.TimestampNS),
			"observedTimeUnixNano": fmt.Sprintf("%d", timestamp),
			"severityNumber":       severityNumber,
			"severityText":         record.Severity,
			"body":                 map[string]any{"stringValue": record.Body},
			"attributes":           otlpAttributes(record.Attributes, "entity", record.Entity, "id", record.ID),
		})
	}
	return map[string]any{
		"resourceLogs": []any{resourceSignal(source, version, "scopeLogs", "logRecords", encoded)},
	}
}

func tracesPayload(source, version string, timestamp int64, spans []contract.TraceSpan) map[string]any {
	encoded := make([]any, 0, len(spans))
	for _, span := range spans {
		entry := map[string]any{
			"traceId":           hexID(span.TraceID, 16),
			"spanId":            hexID(span.SpanID, 8),
			"name":              span.Name,
			"kind":              spanKind(span.Kind),
			"startTimeUnixNano": fmt.Sprintf("%d", span.StartTimestampNS),
			"endTimeUnixNano":   fmt.Sprintf("%d", span.EndTimestampNS),
			"attributes":        otlpAttributes(span.Attributes, "status.code", span.StatusCode),
			"status":            map[string]any{"code": span.StatusCode},
		}
		if span.ParentSpanID != "" {
			entry["parentSpanId"] = hexID(span.ParentSpanID, 8)
		}
		if span.StatusMessage != "" {
			entry["status"].(map[string]any)["message"] = span.StatusMessage
		}
		encoded = append(encoded, entry)
	}
	return map[string]any{
		"resourceSpans": []any{resourceSignal(source, version, "scopeSpans", "spans", encoded)},
	}
}

func resourceMetrics(source, version string, metrics []any) map[string]any {
	scope := map[string]any{
		"scope":   map[string]any{"name": "otex-sdk-go", "version": contract.Version},
		"metrics": metrics,
	}
	return map[string]any{
		"resource":     resource(source, version),
		"scopeMetrics": []any{scope},
	}
}

func resourceSignal(source, version, scopeKey, recordsKey string, records []any) map[string]any {
	scope := map[string]any{
		"scope":    map[string]any{"name": "otex-sdk-go", "version": contract.Version},
		recordsKey: records,
	}
	return map[string]any{
		"resource": resource(source, version),
		scopeKey:   []any{scope},
	}
}

func resource(source, version string) map[string]any {
	return map[string]any{"attributes": []any{
		attribute("service.name", source),
		attribute("service.version", version),
		attribute("telemetry.sdk.name", "otex-sdk-go"),
		attribute("telemetry.sdk.version", contract.Version),
	}}
}

func otlpAttributes(extra map[string]string, pairs ...string) []any {
	attributes := make([]any, 0, len(extra)+len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		attributes = append(attributes, attribute(pairs[i], pairs[i+1]))
	}
	for key, value := range extra {
		if value != "" {
			attributes = append(attributes, attribute(key, value))
		}
	}
	return attributes
}

func attribute(key, value string) map[string]any {
	return map[string]any{"key": key, "value": map[string]any{"stringValue": value}}
}

func spanKind(kind string) string {
	switch strings.ToUpper(kind) {
	case "SERVER":
		return "SPAN_KIND_SERVER"
	case "CLIENT":
		return "SPAN_KIND_CLIENT"
	case "PRODUCER":
		return "SPAN_KIND_PRODUCER"
	case "CONSUMER":
		return "SPAN_KIND_CONSUMER"
	default:
		return "SPAN_KIND_INTERNAL"
	}
}

func hexID(value string, size int) string {
	clean := strings.TrimSpace(value)
	raw := []byte(clean)
	if len(raw) != size {
		sum := sha256.Sum256(raw)
		raw = sum[:]
	}
	id := hex.EncodeToString(raw)
	return id[:size*2]
}

func logRecords(signal any) []contract.LogRecord {
	switch value := signal.(type) {
	case *contract.Batch:
		return value.Logs
	case *contract.LogBatch:
		return value.Records
	default:
		return nil
	}
}

func traceSpans(signal any) []contract.TraceSpan {
	switch value := signal.(type) {
	case *contract.Batch:
		return value.Traces
	case *contract.TraceBatch:
		return value.Spans
	default:
		return nil
	}
}

func signalMeta(signal any) (source, version string, timestamp int64) {
	switch value := signal.(type) {
	case *contract.Batch:
		return value.Source, value.ContractVersion, value.TimestampNS
	case *contract.LogBatch:
		return value.Source, value.ContractVersion, value.TimestampNS
	case *contract.TraceBatch:
		return value.Source, value.ContractVersion, value.TimestampNS
	default:
		return contract.Version, contract.Version, time.Now().UnixNano()
	}
}

func (e *OTLPExporter) Close() error { return nil }
