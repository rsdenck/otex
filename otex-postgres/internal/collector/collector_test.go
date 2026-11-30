package collector

import (
	"context"
	"testing"

	"github.com/rsdenck/otex/otex-postgres/internal/config"
)

func TestNewCollector(t *testing.T) {
	cfg := &config.Config{
		PostgresHost:     "localhost",
		PostgresPort:     5432,
		PostgresUser:     "postgres",
		PostgresPassword: "postgres",
		PostgresDB:       "postgres",
		TimeoutSeconds:   5,
		ScrapeInterval:   30,
	}
	c := New(cfg)
	if c == nil {
		t.Fatal("New() retornou nil")
	}
}

func TestColeta(t *testing.T) {
	cfg := &config.Config{
		PostgresHost:     "localhost",
		PostgresPort:     5432,
		PostgresUser:     "postgres",
		PostgresPassword: "postgres",
		PostgresDB:       "postgres",
		TimeoutSeconds:   5,
		ScrapeInterval:   30,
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
