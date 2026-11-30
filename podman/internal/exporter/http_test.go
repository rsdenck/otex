package exporter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

func TestHTTPExporterPostsBatchWithHeaders(t *testing.T) {
	var gotContentType, gotToken string
	var decoded contract.Batch
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		gotToken = r.Header.Get("X-OTEX-Token")
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &decoded); err != nil {
			t.Errorf("invalid JSON body: %v", err)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	cfg := config.HTTPConfig{
		Enabled: true,
		URL:     server.URL,
		Headers: map[string]string{"X-OTEX-Token": "test"},
	}
	ex := NewHTTP(cfg, exporterLogger())
	if err := ex.Export(context.Background(), testBatch()); err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	if gotContentType != "application/json" || gotToken != "test" {
		t.Fatalf("missing headers: %q/%q", gotContentType, gotToken)
	}
	if err := decoded.Validate(); err != nil {
		t.Fatalf("posted batch is invalid: %v", err)
	}
	if err := ex.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPExporterReportsNon2xx(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "rejected", http.StatusBadRequest)
	}))
	defer server.Close()
	ex := NewHTTP(config.HTTPConfig{URL: server.URL}, exporterLogger())
	if err := ex.Export(context.Background(), testBatch()); err == nil {
		t.Fatal("expected non-2xx error")
	}
}
