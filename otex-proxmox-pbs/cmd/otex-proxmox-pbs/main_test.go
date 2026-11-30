package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/exporter"
)

type stubCollector struct {
	batch contract.Batch
}

func (s *stubCollector) Collect(context.Context) (contract.Batch, error) {
	return s.batch, nil
}

func newStubCollector() *stubCollector {
	batch := contract.NewBatch()
	batch.Observations = append(batch.Observations, contract.NewObservation("server", "server", "pbs"))
	return &stubCollector{batch: batch}
}

type stubExporter struct {
	name      string
	exportErr error
	exported  int
}

func (s *stubExporter) Name() string { return s.name }

func (s *stubExporter) Start(context.Context) error { return nil }

func (s *stubExporter) Export(context.Context, any) error {
	s.exported++
	return s.exportErr
}

func (s *stubExporter) Close() error { return nil }

func TestPrintVersion(t *testing.T) {
	var out bytes.Buffer
	printVersion(&out)
	got := out.String()
	for _, want := range []string{"otex-proxmox-pbs", contract.ModuleVersion, contract.ContractVersion} {
		if !strings.Contains(got, want) {
			t.Errorf("version output %q missing %q", got, want)
		}
	}
}

func TestRunCycleContinuesAfterExporterFailure(t *testing.T) {
	failing := &stubExporter{name: "failing", exportErr: os.ErrClosed}
	working := &stubExporter{name: "working"}
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))

	if err := runCycle(context.Background(), newStubCollector(), []exporter.Exporter{failing, working}, logger); err != nil {
		t.Fatalf("runCycle: %v", err)
	}
	if working.exported != 1 {
		t.Errorf("working exporter calls = %d", working.exported)
	}
	if !strings.Contains(logs.String(), "export failed") {
		t.Errorf("no export failure logged: %q", logs.String())
	}
}
