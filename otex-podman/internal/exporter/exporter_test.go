package exporter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-podman/internal/config"
	"github.com/rsdenck/otex/otex-podman/internal/contract"
)

func TestBuildEnablesEveryConfiguredAdapter(t *testing.T) {
	cfg := config.Default()
	cfg.Exporters.Zabbix.Enabled = true
	cfg.Exporters.JSON.Enabled = true
	cfg.Exporters.HTTP.Enabled = true
	cfg.Exporters.HTTP.URL = "http://127.0.0.1:1/ingest"
	cfg.Exporters.Prometheus.Enabled = true
	cfg.Exporters.Prometheus.Listen = "127.0.0.1:0"
	cfg.Exporters.OTLP.Enabled = true
	cfg.Exporters.OTLP.Endpoint = "http://127.0.0.1:1/otlp"
	cfg.Exporters.OTLPLogs.Enabled = true
	cfg.Exporters.OTLPLogs.Endpoint = "http://127.0.0.1:1/otlp"
	cfg.Exporters.OTLPTraces.Enabled = true
	cfg.Exporters.OTLPTraces.Endpoint = "http://127.0.0.1:1/otlp"

	adapters, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(adapters) != 7 {
		t.Fatalf("Build() returned %d adapters, want 7", len(adapters))
	}
}

type capturedSignal struct {
	signal  string
	payload map[string]any
}

func TestExportFanOutOverHTTP(t *testing.T) {
	payloads := make(chan capturedSignal, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
		}
		var decoded map[string]any
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Errorf("decode body: %v", err)
		}
		payloads <- capturedSignal{signal: r.Header.Get("X-OTEX-Signal"), payload: decoded}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	cfg := config.Default()
	cfg.Exporters.HTTP.Enabled = true
	cfg.Exporters.HTTP.URL = server.URL
	adapters, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	defer func() { _ = CloseAll(adapters) }()

	batch := contract.NewBatch()
	obs := contract.NewObservation("container", "abc123", "web")
	obs.Set("cpu_usage_percent", contract.TypeGauge, "%", 12.5)
	batch.MergeObservation(obs)
	record := contract.NewLogRecord("container", "abc123", "INFO", 9, "container started")
	batch.AddLog(record)
	span := contract.NewTraceSpan("trace-1", "span-1", "collect.container", "INTERNAL", time.Now(), time.Now())
	batch.AddTrace(span)

	ctx := context.Background()
	for _, adapter := range adapters {
		if err := adapter.Export(ctx, &batch); err != nil {
			t.Fatalf("Export(%s) error = %v", adapter.Name(), err)
		}
	}

	seen := map[string]bool{}
	for i := 0; i < 3; i++ {
		select {
		case captured := <-payloads:
			if captured.payload == nil {
				t.Fatal("empty payload")
			}
			seen[captured.signal] = true
		case <-time.After(2 * time.Second):
			t.Fatal("timed out waiting for exported payload")
		}
	}
	for _, signal := range []string{"metrics", "logs", "traces"} {
		if !seen[signal] {
			t.Errorf("signal %s was not exported", signal)
		}
	}
}
