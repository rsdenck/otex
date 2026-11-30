package exporter

import (
	"io"
	"log/slog"
	"path/filepath"
	"testing"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

func exporterLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestZabbixKeyAndDiscoveryConversion(t *testing.T) {
	obs := contractObservation("container", "cid1", "web")
	if got := ZabbixKey(obs, "cpu_percent"); got != "podman.container.cpu_percent[cid1]" {
		t.Fatalf("unexpected key: %s", got)
	}
	host := contractObservation("host", "host", "node")
	if got := ZabbixKey(host, "api_available"); got != "podman.host.api_available" {
		t.Fatalf("unexpected host key: %s", got)
	}
	if got := ZabbixDiscoveryKey("container"); got != "podman.container.discovery" {
		t.Fatalf("unexpected discovery key: %s", got)
	}
	rows := DiscoveryToZabbix(contractDiscovery("container", map[string]string{"id": "cid1", "pod_name": "mypod"}))
	if len(rows) != 1 {
		t.Fatalf("unexpected rows: %#v", rows)
	}
	if rows[0]["{#PODMAN.ID}"] != "cid1" || rows[0]["{#PODMAN.POD_NAME}"] != "mypod" {
		t.Fatalf("unexpected macros: %#v", rows[0])
	}
}

func TestBuildCreatesEveryEnabledAdapter(t *testing.T) {
	cfg := config.Default()
	cfg.Exporters.Zabbix = config.ZabbixConfig{Enabled: true, Server: "127.0.0.1:10051", Host: "node", BatchSize: 10}
	cfg.Exporters.JSON = config.JSONConfig{Enabled: true, Path: filepath.Join(t.TempDir(), "batch.json")}
	cfg.Exporters.HTTP = config.HTTPConfig{Enabled: true, URL: "http://127.0.0.1:8080/ingest"}
	cfg.Exporters.Prometheus = config.PrometheusConfig{Enabled: true, Listen: "127.0.0.1:0", Path: "/metrics"}
	cfg.Exporters.OTLP = config.OTLPConfig{Enabled: true, Endpoint: "http://127.0.0.1:4318/v1/metrics"}

	exporters, err := Build(cfg, exporterLogger())
	if err != nil {
		t.Fatalf("Build failed: %v", err)
	}
	if len(exporters) != 5 {
		t.Fatalf("expected 5 exporters, got %d", len(exporters))
	}
	if err := CloseAll(exporters); err != nil {
		t.Fatalf("CloseAll failed: %v", err)
	}
}

func TestBuildReturnsNoAdaptersByDefault(t *testing.T) {
	exporters, err := Build(config.Default(), exporterLogger())
	if err != nil {
		t.Fatal(err)
	}
	if len(exporters) != 0 {
		t.Fatalf("expected no exporters, got %d", len(exporters))
	}
}

func contractObservation(entity, id, name string) contract.Observation {
	obs := contract.NewObservation(entity, id, name)
	obs.Set("cpu_percent", contract.TypeGauge, "percent", 1.5)
	return obs
}

func contractDiscovery(name string, row map[string]string) contract.Discovery {
	return contract.Discovery{Name: name, Data: []map[string]string{row}}
}
