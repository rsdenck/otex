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

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

// HTTPExporter posts the normalized batch to an HTTP/JSON endpoint.
type HTTPExporter struct {
	cfg    config.HTTPConfig
	client *http.Client
	logger *slog.Logger
}

// NewHTTP creates an HTTP exporter.
func NewHTTP(cfg config.HTTPConfig, logger *slog.Logger) *HTTPExporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &HTTPExporter{
		cfg:    cfg,
		client: &http.Client{Timeout: 15 * time.Second},
		logger: logger,
	}
}

func (e *HTTPExporter) Name() string { return "http" }

func (e *HTTPExporter) Start(context.Context) error { return nil }

func (e *HTTPExporter) Export(ctx context.Context, batch contract.Batch) error {
	payload, err := json.Marshal(batch)
	if err != nil {
		return fmt.Errorf("marshal http batch: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.cfg.URL, bytes.NewReader(payload))
	if err != nil {
		return fmt.Errorf("create http request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "otex-podman/0.1.0")
	for key, value := range e.cfg.Headers {
		req.Header.Set(key, value)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("post batch: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("http exporter status %d: %s", resp.StatusCode, string(body))
	}
	e.logger.Debug("http batch accepted", "status", resp.StatusCode)
	return nil
}

func (e *HTTPExporter) Close() error {
	e.client.CloseIdleConnections()
	return nil
}
