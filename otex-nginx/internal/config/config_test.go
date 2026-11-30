package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("NGINX_URL")
	os.Unsetenv("NGINX_TIMEOUT_SECONDS")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() retornou erro: %v", err)
	}
	if cfg.NginxURL == "" {
		t.Error("NginxURL nao pode estar vazio")
	}
	if cfg.TimeoutSeconds <= 0 {
		t.Error("TimeoutSeconds deve ser > 0")
	}
}
