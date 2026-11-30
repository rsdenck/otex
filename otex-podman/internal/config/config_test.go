// Copyright (c) 2026 rsdenck
// Testes unitários para configuração

package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig("test-host", "test-host")
	if cfg.HostID != "test-host" {
		t.Errorf("host_id esperado test-host, obtido %s", cfg.HostID)
	}
	if cfg.HostName != "test-host" {
		t.Errorf("host_name esperado test-host, obtido %s", cfg.HostName)
	}
	if !cfg.OTLP.Enabled {
		t.Error("OTLP deve estar habilitado por padrão")
	}
	if cfg.Podman.SocketPath != "/run/podman/podman.sock" {
		t.Errorf("socket path esperado /run/podman/podman.sock, obtido %s", cfg.Podman.SocketPath)
	}
}

func TestLoadFromFile(t *testing.T) {
	// Criar arquivo YAML temporário
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")
	content := []byte(`
host_id: "test-host"
host_name: "test-host"
otlp:
  endpoint: "10.190.90.60:4317"
  insecure: true
`)
	if err := os.WriteFile(configFile, content, 0644); err != nil {
		t.Fatalf("criar arquivo de teste: %v", err)
	}

	cfg, err := Load(configFile)
	if err != nil {
		t.Fatalf("carregar configuração: %v", err)
	}
	if cfg.HostID != "test-host" {
		t.Errorf("host_id esperado test-host, obtido %s", cfg.HostID)
	}
	if cfg.OTLP.Endpoint != "10.190.90.60:4317" {
		t.Errorf("endpoint esperado 10.190.90.60:4317, obtido %s", cfg.OTLP.Endpoint)
	}
	if !cfg.OTLP.Insecure {
		t.Error("insecure deve ser true")
	}
}

func TestValidateEmptyHostID(t *testing.T) {
	cfg := &Config{}
	err := cfg.validate()
	if err == nil {
		t.Error("deveria falhar com host_id vazio")
	}
}
