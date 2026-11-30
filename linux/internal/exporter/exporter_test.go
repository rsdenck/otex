package exporter

import (
	"context"
	"testing"

	sdkconfig "github.com/rsdenck/otex/sdk/go/config"
)

func TestBuildEnablesConfiguredAdapters(t *testing.T) {
	cfg := sdkconfig.ExportersConfig{}
	cfg.HTTP.Enabled = true
	cfg.HTTP.URL = "https://collector.example.test/ingest"
	cfg.OTLP.Enabled = true
	cfg.OTLP.Endpoint = "https://collector.example.test/otlp"
	cfg.OTLPLogs.Enabled = true
	cfg.OTLPLogs.Endpoint = "https://collector.example.test/otlp"

	adapters, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if len(adapters) != 3 {
		t.Fatalf("Build() returned %d adapters, want 3", len(adapters))
	}
	if err := StartAll(context.Background(), nil); err != nil {
		t.Fatalf("StartAll(nil) error = %v", err)
	}
}
