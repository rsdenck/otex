package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("POSTGRES_HOST")
	os.Unsetenv("POSTGRES_PORT")
	os.Unsetenv("POSTGRES_TIMEOUT_SECONDS")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() retornou erro: %v", err)
	}
	if cfg.PostgresHost == "" {
		t.Error("PostgresHost nao pode estar vazio")
	}
	if cfg.PostgresPort <= 0 {
		t.Error("PostgresPort deve ser > 0")
	}
}
