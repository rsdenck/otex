package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	os.Unsetenv("SPRING_BOOT_URL")
	os.Unsetenv("SPRING_BOOT_TIMEOUT_SECONDS")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() retornou erro: %v", err)
	}
	if cfg.SpringBootURL == "" {
		t.Error("SpringBootURL nao pode estar vazio")
	}
	if cfg.TimeoutSeconds <= 0 {
		t.Error("TimeoutSeconds deve ser > 0")
	}
}
