package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

// HTTPExporter posts every signal as JSON to a configurable endpoint. It is
// the simplest integration for custom collectors and telemetry gateways.
type HTTPExporter struct {
	cfg    config.HTTPConfig
	client *http.Client
	logger *slog.Logger
}

// NewHTTP creates an HTTP JSON exporter.
func NewHTTP(cfg config.HTTPConfig, logger *slog.Logger) *HTTPExporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPExporter{cfg: cfg, client: &http.Client{Timeout: 20 * time.Second}, logger: logger}
}

func (e *HTTPExporter) Name() string { return "http" }

func (e *HTTPExporter) Start(context.Context) error { return nil }

func (e *HTTPExporter) Export(ctx context.Context, signal any) error {
	for _, payload := range SplitSignals(signal) {
		if err := e.post(ctx, payload); err != nil {
			return err
		}
	}
	return nil
}

func (e *HTTPExporter) post(ctx context.Context, payload any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal http payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.cfg.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "otex-sdk-go/"+contract.Version)
	req.Header.Set("X-OTEX-Signal", signalName(payload))
	for key, value := range e.cfg.Headers {
		req.Header.Set(key, value)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("post to %s: %w", e.cfg.URL, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http exporter returned %s", strings.TrimSpace(resp.Status))
	}
	e.logger.Debug("http signal sent", "status", resp.StatusCode)
	return nil
}

// SplitSignals expands a full batch into metric, log and trace payloads.
func SplitSignals(signal any) []any {
	switch value := signal.(type) {
	case *contract.Batch:
		if value == nil {
			return nil
		}
		clone := *value
		clone.Logs = nil
		clone.Traces = nil
		out := []any{&clone}
		if len(value.Logs) > 0 {
			out = append(out, &contract.LogBatch{
				Source: value.Source, ContractVersion: value.ContractVersion,
				Timestamp: value.Timestamp, TimestampNS: value.TimestampNS, Records: value.Logs,
			})
		}
		if len(value.Traces) > 0 {
			out = append(out, &contract.TraceBatch{
				Source: value.Source, ContractVersion: value.ContractVersion,
				Timestamp: value.Timestamp, TimestampNS: value.TimestampNS, Spans: value.Traces,
			})
		}
		return out
	case *contract.LogBatch, *contract.TraceBatch:
		return []any{signal}
	default:
		return nil
	}
}

func signalName(payload any) string {
	switch payload.(type) {
	case *contract.Batch:
		return "metrics"
	case *contract.LogBatch:
		return "logs"
	case *contract.TraceBatch:
		return "traces"
	default:
		return "unknown"
	}
}

func (e *HTTPExporter) Close() error { return nil }
