package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("TRAEFIK_URL")
	os.Unsetenv("TRAEFIK_TIMEOUT_SECONDS")
	os.Unsetenv("TRAEFIK_SCRAPE_INTERVAL")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() retornou erro: %v", err)
	}
	if cfg.TraefikURL == "" {
		t.Error("TraefikURL nao pode estar vazio")
	}
	if cfg.TimeoutSeconds <= 0 {
		t.Error("TimeoutSeconds deve ser > 0")
	}
	if cfg.ScrapeInterval <= 0 {
		t.Error("ScrapeInterval deve ser > 0")
	}
}

func TestValidateEmptyURL(t *testing.T) {
	os.Setenv("TRAEFIK_URL", "")
	defer os.Unsetenv("TRAEFIK_URL")

	_, err := Load("")
	if err == nil {
		t.Error("esperava erro para URL vazia")
	}
}
