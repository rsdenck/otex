package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-traefik/internal/config"
)

func TestNewCollector(t *testing.T) {
	cfg := &config.Config{
		TraefikURL:      "http://localhost:8080",
		TraefikAPIPath:  "/api",
		TimeoutSeconds:  5,
		ScrapeInterval:  30,
	}
	c := New(cfg)
	if c == nil {
		t.Fatal("New() retornou nil")
	}
	if c.client.Timeout != 5*time.Second {
		t.Errorf("timeout esperado 5s, obteve %v", c.client.Timeout)
	}
}

func TestCollectEndpoint(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"version":"3.0.0","buildDate":"2026-01-01"}`))
	}))
	defer ts.Close()

	cfg := &config.Config{
		TraefikURL:      ts.URL,
		TraefikAPIPath:  "/api",
		TimeoutSeconds:  5,
		ScrapeInterval:  30,
	}
	c := New(cfg)

	batch, err := c.Coleta(context.Background())
	if err != nil {
		t.Fatalf("Coleta() retornou erro: %v", err)
	}
	if batch == nil {
		t.Fatal("batch nao pode ser nil")
	}
	if len(batch.Resources) == 0 {
		t.Error("esperava pelo menos um recurso")
	}
}
