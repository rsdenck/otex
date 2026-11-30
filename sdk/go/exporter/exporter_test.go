package exporter

import (
	"strings"
	"testing"
	"time"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

func TestBuildNames(t *testing.T) {
	cfg := config.ExportersConfig{}
	cfg.Zabbix.Enabled = true
	cfg.Zabbix.Host = "host"
	cfg.HTTP.Enabled = true
	cfg.HTTP.URL = "https://example.test/ingest"
	cfg.OTLP.Enabled = true
	cfg.OTLP.Endpoint = "https://example.test/otlp"
	cfg.OTLPLogs.Enabled = true
	cfg.OTLPLogs.Endpoint = "https://example.test/otlp"
	cfg.OTLPTraces.Enabled = true
	cfg.OTLPTraces.Endpoint = "https://example.test/otlp"

	adapters, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	want := map[string]bool{"zabbix": false, "http": false, "otlp_metrics": false, "otlp_logs": false, "otlp_traces": false}
	for _, adapter := range adapters {
		if _, ok := want[adapter.Name()]; !ok {
			t.Fatalf("unexpected adapter %q", adapter.Name())
		}
		want[adapter.Name()] = true
	}
	for name, found := range want {
		if !found {
			t.Errorf("adapter %q was not built", name)
		}
	}
}

func TestSplitSignals(t *testing.T) {
	batch := contract.NewBatch("otex-test", "test.contract.v1.0.0")
	batch.AddLog(contract.NewLogRecord("otex-test", "test.contract.v1.0.0", "host", "host", "INFO", 9, "hello"))
	batch.AddTrace(contract.NewTraceSpan("otex-test", "test.contract.v1.0.0", "t", "s", "collect", "INTERNAL", time.Now(), time.Now()))
	signals := SplitSignals(&batch)
	if len(signals) != 3 {
		t.Fatalf("SplitSignals() returned %d signals, want 3", len(signals))
	}
}

func TestBuildZabbixItems(t *testing.T) {
	batch := contract.NewBatch("otex-test", "test.contract.v1.0.0")
	batch.AddDiscovery("container", []map[string]string{{"id": "abc"}})
	batch.AddLog(contract.NewLogRecord("otex-test", "test.contract.v1.0.0", "container", "abc", "INFO", 9, "started"))
	obs := contract.NewObservation("otex-test", "test.contract.v1.0.0", "container", "abc", "web")
	obs.Set("cpu_percent", contract.TypeGauge, "percent", 12.5)
	batch.MergeObservation(obs)
	items := BuildZabbixItems(batch, "default-host")
	if len(items) != 3 {
		t.Fatalf("BuildZabbixItems() returned %d items, want 3", len(items))
	}
	foundMetric := false
	for _, item := range items {
		if strings.HasPrefix(item.Key, "otex.container.cpu_percent") {
			foundMetric = true
			if item.Value != "12.5" {
				t.Fatalf("unexpected metric value %q", item.Value)
			}
		}
	}
	if !foundMetric {
		t.Fatal("metric item missing")
	}
}
