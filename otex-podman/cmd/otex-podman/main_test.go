package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rsdenck/otex/otex-podman/internal/client"
	"github.com/rsdenck/otex/otex-podman/internal/collector"
	"github.com/rsdenck/otex/otex-podman/internal/config"
	podexporter "github.com/rsdenck/otex/otex-podman/internal/exporter"
	"github.com/rsdenck/otex/sdk/go/contract"
)

type captureExporter struct {
	name   string
	signal any
	err    error
}

func (e *captureExporter) Name() string                { return e.name }
func (e *captureExporter) Start(context.Context) error { return nil }
func (e *captureExporter) Close() error                { return nil }
func (e *captureExporter) Export(_ context.Context, signal any) error {
	e.signal = signal
	return e.err
}

func TestRunCyclePassesBatchPointerToAdapters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte("{}"))
	}))
	defer server.Close()

	cfg := config.Default()
	cfg.Endpoint = server.URL
	cfg.HostName = "podman-test-node"
	api, err := client.New(cfg, nil)
	if err != nil {
		t.Fatalf("client.New() error = %v", err)
	}
	coll := collector.New(cfg, api, nil)

	good := &captureExporter{name: "good"}
	broken := &captureExporter{name: "broken", err: fmt.Errorf("backend unavailable")}
	adapters := []podexporter.Exporter{good, broken}

	if err := runCycle(context.Background(), coll, adapters, slog.Default()); err != nil {
		t.Fatalf("runCycle() error = %v", err)
	}
	batch, ok := good.signal.(*contract.Batch)
	if !ok {
		t.Fatalf("adapter received %T, want *contract.Batch", good.signal)
	}
	if batch.Source == "" || batch.ContractVersion == "" {
		t.Errorf("batch metadata is empty: source=%q contract=%q", batch.Source, batch.ContractVersion)
	}
	if broken.signal == nil {
		t.Error("adapter failure stopped the remaining exports")
	}
}
