package exporter

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

func TestJSONExporterWritesValidBatch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "batch.json")
	ex, err := NewJSON(config.JSONConfig{Path: path})
	if err != nil {
		t.Fatal(err)
	}
	batch := testBatch()
	if err := ex.Export(context.Background(), batch); err != nil {
		t.Fatal(err)
	}
	if err := ex.Close(); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var decoded contract.Batch
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatalf("exported batch is invalid: %v", err)
	}
	if len(decoded.Observations) != 3 || len(decoded.Discoveries) != 1 {
		t.Fatalf("unexpected exported batch: %#v", decoded)
	}
}
