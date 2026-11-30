package exporter

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

// JSONExporter writes the normalized batch as pretty JSON to stdout or a file.
type JSONExporter struct {
	path   string
	writer io.Writer
	file   *os.File
}

// NewJSON creates a JSON exporter.
func NewJSON(cfg config.JSONConfig) (*JSONExporter, error) {
	path := cfg.Path
	if path == "" {
		path = "stdout"
	}
	if path == "stdout" {
		return &JSONExporter{path: path, writer: os.Stdout}, nil
	}
	file, err := os.OpenFile(filepath.Clean(path), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, fmt.Errorf("open json output %s: %w", path, err)
	}
	return &JSONExporter{path: path, writer: file, file: file}, nil
}

func (e *JSONExporter) Name() string { return "json" }

func (e *JSONExporter) Start(context.Context) error { return nil }

func (e *JSONExporter) Export(_ context.Context, batch contract.Batch) error {
	encoder := json.NewEncoder(e.writer)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(batch); err != nil {
		return fmt.Errorf("encode json batch: %w", err)
	}
	return nil
}

func (e *JSONExporter) Close() error {
	if e.file != nil {
		return e.file.Close()
	}
	return nil
}
