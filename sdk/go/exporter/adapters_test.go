package exporter

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

const testContract = "otex.test.v1.0.0"

func adapterFixtureBatch() contract.Batch {
	batch := contract.NewBatch("otex-test", testContract)
	obs := contract.NewObservation("otex-test", testContract, "container", "abc123", "web")
	obs.Set("cpu_percent", contract.TypeGauge, "percent", 12.5)
	obs.Set("restarts", contract.TypeCounter, "count", 3)
	obs.SetLabel("state", "running")
	batch.MergeObservation(obs)

	log := contract.NewLogRecord("otex-test", testContract, "container", "abc123", "ERROR", 13, "health check failed")
	log.SetAttribute("probe", "ready")
	batch.AddLog(log)

	start := time.Unix(1_700_000_000, 0)
	span := contract.NewTraceSpan("otex-test", testContract, "trace-1", "span-1", "collect.container", "INTERNAL", start, start.Add(time.Millisecond))
	span.StatusCode = "STATUS_CODE_ERROR"
	span.SetAttribute("collector", "stats")
	batch.AddTrace(span)
	return batch
}

func TestAdapterFixtureIsValid(t *testing.T) {
	batch := adapterFixtureBatch()
	if err := batch.Validate(); err != nil {
		t.Fatalf("fixture batch is invalid: %v", err)
	}
}

func TestOTLPAdaptersPostEachSignal(t *testing.T) {
	type capture struct {
		path string
		body string
	}
	var captured []capture
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		captured = append(captured, capture{path: r.URL.Path, body: string(body)})
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ctx := context.Background()
	batch := adapterFixtureBatch()
	signals := SplitSignals(&batch)

	metrics := NewOTLPMetrics(config.OTLPConfig{Endpoint: server.URL}, nil)
	if err := metrics.Export(ctx, signals[0]); err != nil {
		t.Fatalf("export metrics: %v", err)
	}
	logs := NewOTLPLogs(config.OTLPConfig{Endpoint: server.URL}, nil)
	if err := logs.Export(ctx, signals[1]); err != nil {
		t.Fatalf("export logs: %v", err)
	}
	traces := NewOTLPTraces(config.OTLPConfig{Endpoint: server.URL}, nil)
	if err := traces.Export(ctx, signals[2]); err != nil {
		t.Fatalf("export traces: %v", err)
	}

	if len(captured) != 3 {
		t.Fatalf("received %d requests, want 3", len(captured))
	}
	wantPaths := []string{"/v1/metrics", "/v1/logs", "/v1/traces"}
	for i, want := range wantPaths {
		if captured[i].path != want {
			t.Errorf("request %d path = %q, want %q", i, captured[i].path, want)
		}
	}
	if !strings.Contains(captured[0].body, `"name":"cpu_percent"`) || !strings.Contains(captured[0].body, `AGGREGATION_TEMPORALITY_CUMULATIVE`) {
		t.Errorf("metrics payload missing gauge/counter data: %s", captured[0].body)
	}
	if !strings.Contains(captured[1].body, "SEVERITY_NUMBER_ERROR") || !strings.Contains(captured[1].body, "health check failed") {
		t.Errorf("logs payload missing severity/body: %s", captured[1].body)
	}
	if !strings.Contains(captured[2].body, "collect.container") || !strings.Contains(captured[2].body, "STATUS_CODE_ERROR") {
		t.Errorf("traces payload missing span/status: %s", captured[2].body)
	}
}

func TestPrometheusAdapterRendersLatestBatch(t *testing.T) {
	exporter := NewPrometheus(config.PrometheusConfig{}, nil)
	batch := adapterFixtureBatch()
	if err := exporter.Export(context.Background(), &batch); err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	recorder := httptest.NewRecorder()
	exporter.handle(recorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	body := recorder.Body.String()
	if !strings.Contains(body, "# TYPE cpu_percent_percent gauge") {
		t.Errorf("missing metric type line: %s", body)
	}
	if !strings.Contains(body, `entity="container"`) || !strings.Contains(body, `id="abc123"`) || !strings.Contains(body, `state="running"`) {
		t.Errorf("missing labels: %s", body)
	}
	if !strings.Contains(body, "cpu_percent_percent{") || !strings.Contains(body, " 12.5\n") {
		t.Errorf("missing metric value: %s", body)
	}
}

func TestJSONAdapterWritesAllSignals(t *testing.T) {
	path := filepath.Join(t.TempDir(), "telemetry.ndjson")
	exporter, err := NewJSON(config.JSONConfig{Path: path, NDJSON: true})
	if err != nil {
		t.Fatalf("NewJSON() error = %v", err)
	}
	batch := adapterFixtureBatch()
	signals := SplitSignals(&batch)
	for _, signal := range signals {
		if err := exporter.Export(context.Background(), signal); err != nil {
			t.Fatalf("Export() error = %v", err)
		}
	}
	if err := exporter.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(lines) != 3 {
		t.Fatalf("wrote %d lines, want 3", len(lines))
	}
	wantSignals := []string{"otex.metrics", "otex.logs", "otex.traces"}
	for i, line := range lines {
		var envelope struct {
			Signal string `json:"signal"`
		}
		if err := json.Unmarshal([]byte(line), &envelope); err != nil {
			t.Fatalf("line %d is not JSON: %v", i, err)
		}
		if envelope.Signal != wantSignals[i] {
			t.Errorf("line %d signal = %q, want %q", i, envelope.Signal, wantSignals[i])
		}
	}
}

func TestZabbixAdapterUsesSenderProtocol(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	payloads := make(chan []byte, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		header := make([]byte, 13)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		if string(header[:5]) != zabbixHeader {
			return
		}
		body := make([]byte, binary.LittleEndian.Uint64(header[5:13]))
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		payloads <- body

		response, _ := json.Marshal(senderResponse{Response: "success"})
		frame := make([]byte, 13+len(response))
		copy(frame, []byte(zabbixHeader))
		binary.LittleEndian.PutUint64(frame[5:13], uint64(len(response)))
		copy(frame[13:], response)
		_, _ = conn.Write(frame)
	}()

	exporter := NewZabbix(config.ZabbixConfig{Server: listener.Addr().String(), Host: "rhel-node", BatchSize: 100}, nil)
	batch := adapterFixtureBatch()
	if err := exporter.Export(context.Background(), &batch); err != nil {
		t.Fatalf("Export() error = %v", err)
	}

	select {
	case payload := <-payloads:
		text := string(payload)
		if !strings.Contains(text, `"host":"rhel-node"`) || !strings.Contains(text, `"request":"sender data"`) {
			t.Errorf("unexpected sender payload: %s", text)
		}
		if !strings.Contains(text, "cpu_percent") {
			t.Errorf("sender payload missing metric item: %s", text)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("timed out waiting for sender payload")
	}
}

func TestZabbixAdapterRejectsFailedResponse(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		header := make([]byte, 13)
		if _, err := io.ReadFull(conn, header); err != nil {
			return
		}
		body := make([]byte, binary.LittleEndian.Uint64(header[5:13]))
		if _, err := io.ReadFull(conn, body); err != nil {
			return
		}
		response, _ := json.Marshal(senderResponse{Response: "failed", Error: "invalid host"})
		frame := make([]byte, 13+len(response))
		copy(frame, []byte(zabbixHeader))
		binary.LittleEndian.PutUint64(frame[5:13], uint64(len(response)))
		copy(frame[13:], response)
		_, _ = conn.Write(frame)
	}()

	exporter := NewZabbix(config.ZabbixConfig{Server: listener.Addr().String(), Host: "rhel-node"}, nil)
	batch := adapterFixtureBatch()
	err = exporter.Export(context.Background(), &batch)
	if err == nil || !bytes.Contains([]byte(err.Error()), []byte("invalid host")) {
		t.Fatalf("Export() error = %v, want rejected batch error", err)
	}
}
