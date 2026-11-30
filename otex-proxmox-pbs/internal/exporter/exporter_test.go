package exporter

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
)

type stubExporter struct {
	name      string
	startErr  error
	exportErr error
	closeErr  error
	started   bool
	exported  int
	closed    bool
}

func (s *stubExporter) Name() string { return s.name }

func (s *stubExporter) Start(context.Context) error {
	s.started = true
	return s.startErr
}

func (s *stubExporter) Export(context.Context, any) error {
	s.exported++
	return s.exportErr
}

func (s *stubExporter) Close() error {
	s.closed = true
	return s.closeErr
}

func TestBuildUsesConfiguredAdapters(t *testing.T) {
	cfg := config.Default()
	built, err := Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(built) != 0 {
		t.Fatalf("default config enabled %d exporters", len(built))
	}

	cfg.Exporters.HTTP.Enabled = true
	cfg.Exporters.HTTP.URL = "https://collector.example.test/ingest"
	built, err = Build(cfg, nil)
	if err != nil {
		t.Fatalf("Build with HTTP: %v", err)
	}
	if len(built) != 1 || built[0].Name() != "http" {
		t.Fatalf("built exporters = %#v", built)
	}
	if err := CloseAll(built); err != nil {
		t.Fatalf("CloseAll: %v", err)
	}
}

func TestStartAndCloseAll(t *testing.T) {
	first := &stubExporter{name: "first"}
	second := &stubExporter{name: "second"}
	if err := StartAll(context.Background(), []Exporter{first, second}); err != nil {
		t.Fatalf("StartAll: %v", err)
	}
	if !first.started || !second.started {
		t.Error("not all exporters started")
	}

	second.closeErr = errors.New("close failure")
	if err := CloseAll([]Exporter{first, second}); err == nil || !strings.Contains(err.Error(), "second: close failure") {
		t.Errorf("CloseAll = %v", err)
	}
	if !first.closed || !second.closed {
		t.Error("not all exporters closed")
	}
}
