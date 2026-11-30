package exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

type jsonEnvelope struct {
	Signal string `json:"signal"`
	Data   any    `json:"data"`
}

// JSONExporter writes every signal as JSON to stdout or a file. NDJSON mode is
// recommended for continuous collection.
type JSONExporter struct {
	path   string
	ndjson bool
	writer io.Writer
	file   *os.File
	mu     sync.Mutex
}

// NewJSON creates a JSON exporter.
func NewJSON(cfg config.JSONConfig) (*JSONExporter, error) {
	path := cfg.Path
	if path == "" {
		path = "stdout"
	}
	if path == "stdout" {
		return &JSONExporter{path: path, ndjson: cfg.NDJSON, writer: os.Stdout}, nil
	}
	file, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open json output %s: %w", path, err)
	}
	return &JSONExporter{path: path, ndjson: cfg.NDJSON, writer: file, file: file}, nil
}

func (e *JSONExporter) Name() string { return "json" }

func (e *JSONExporter) Start(context.Context) error { return nil }

func (e *JSONExporter) Export(_ context.Context, signal any) error {
	envelope := jsonEnvelope{Signal: "unknown", Data: signal}
	switch value := signal.(type) {
	case *contract.Batch:
		envelope.Signal = "otex.metrics"
		envelope.Data = value
	case *contract.LogBatch:
		envelope.Signal = "otex.logs"
		envelope.Data = value
	case *contract.TraceBatch:
		envelope.Signal = "otex.traces"
		envelope.Data = value
	default:
		return nil
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	encoder := json.NewEncoder(e.writer)
	if !e.ndjson {
		encoder.SetIndent("", "  ")
	}
	if err := encoder.Encode(envelope); err != nil {
		return fmt.Errorf("encode json signal %s: %w", envelope.Signal, err)
	}
	return nil
}

func (e *JSONExporter) Close() error {
	if e.file != nil {
		return e.file.Close()
	}
	return nil
}
