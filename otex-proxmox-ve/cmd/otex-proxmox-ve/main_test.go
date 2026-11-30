package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/collector"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/config"
	pvexporter "github.com/rsdenck/otex/otex-proxmox-ve/internal/exporter"
	sdkcontract "github.com/rsdenck/otex/sdk/go/contract"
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

func TestVersionFlagPrintsModuleAndContract(t *testing.T) {
	oldArgs, oldStdout := os.Args, os.Stdout
	defer func() {
		os.Args, os.Stdout = oldArgs, oldStdout
		*showVersion = false
	}()
	os.Args = []string{"otex-proxmox-ve", "-version"}
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = writer
	main()
	_ = writer.Close()
	output, err := io.ReadAll(reader)
	if err != nil {
		t.Fatal(err)
	}
	_ = reader.Close()
	got := string(output)
	if !strings.Contains(got, "otex-proxmox-ve 0.1.0") || !strings.Contains(got, "contract proxmox_ve.inventory.v1.0.0") {
		t.Fatalf("unexpected -version output: %q", got)
	}
}

func TestRunCyclePassesBatchPointerToAdapters(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/version") {
			_, _ = w.Write([]byte(`{"data":{"version":"8.2.2"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"data":[]}`))
	}))
	defer server.Close()

	cfg := config.Default()
	cfg.Endpoint = server.URL
	cfg.HostName = "pve-node"
	api, err := client.New(cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()
	coll := collector.New(cfg, api, nil)

	good := &captureExporter{name: "good"}
	broken := &captureExporter{name: "broken", err: fmt.Errorf("backend unavailable")}
	adapters := []pvexporter.Exporter{good, broken}

	if err := runCycle(context.Background(), coll, adapters, slog.Default()); err != nil {
		t.Fatalf("runCycle() error = %v", err)
	}
	batch, ok := good.signal.(*sdkcontract.Batch)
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
