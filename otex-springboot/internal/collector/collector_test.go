package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-springboot/internal/config"
)

func TestNewCollector(t *testing.T) {
	cfg := &config.Config{
		SpringBootURL:   "http://localhost:8080",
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
		w.Write([]byte(`{"status":"UP","components":{"db":{"status":"UP"}}}`))
	}))
	defer ts.Close()

	cfg := &config.Config{
		SpringBootURL:  ts.URL,
		TimeoutSeconds: 5,
		ScrapeInterval: 30,
	}
	c := New(cfg)

	batch, err := c.Coleta(context.Background())
	if err != nil {
		t.Fatalf("Coleta() retornou erro: %v", err)
	}
	if batch == nil {
		t.Fatal("batch nao pode ser nil")
	}
}
