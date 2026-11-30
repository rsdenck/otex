package exporter

import (
	"log/slog"
	"testing"

	"github.com/rsdenck/otex/otex-traefik/internal/config"
)

func TestNewExporter(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(nil, nil))
	cfg := &config.Config{
		TraefikURL:       "http://localhost:8080",
		TraefikToken:     "token123",
		TimeoutSeconds:   10,
		ScrapeInterval:   30,
		ZabbixHost:       "localhost",
		ZabbixPort:       10051,
		MetricsListen:    ":9190",
		ExporterListen:   ":9191",
	}

	exp, err := New(cfg, logger)
	if err != nil {
		t.Fatalf("New() retornou erro: %v", err)
	}
	if exp == nil {
		t.Fatal("New() retornou nil")
	}
	if exp.coll == nil {
		t.Error("collector nao pode ser nil")
	}
	if !exp.IsRunning() {
		t.Log("exporter nao esta rodando (esperado, Start() nao foi chamado)")
	}
}
