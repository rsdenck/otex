package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultIsValidAndSafe(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config invalid: %v", err)
	}
	if cfg.Exporters.Zabbix.Enabled || cfg.Exporters.HTTP.Enabled || cfg.Exporters.Prometheus.Enabled || cfg.Exporters.OTLP.Enabled {
		t.Fatal("no exporter should be enabled by default")
	}
	if cfg.TLS.InsecureSkipVerify {
		t.Fatal("TLS verification must be enabled by default")
	}
}

func TestLoadJSONAndEnvironmentOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	document := `{
  "endpoint": "http://127.0.0.1:8899",
  "interval_seconds": 5,
  "timeout_seconds": 3,
  "exporters": {"zabbix": {"enabled": true, "host": "pve-node"}}
}`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTEX_PODMAN_ZABBIX_SERVER", "zabbix.example:10051")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Endpoint != "http://127.0.0.1:8899" {
		t.Fatalf("unexpected endpoint: %s", cfg.Endpoint)
	}
	if cfg.Interval != 5*time.Second || cfg.Timeout != 3*time.Second {
		t.Fatalf("durations not materialised: %s/%s", cfg.Interval, cfg.Timeout)
	}
	if cfg.Exporters.Zabbix.Server != "zabbix.example:10051" {
		t.Fatalf("env override failed: %s", cfg.Exporters.Zabbix.Server)
	}
	if !cfg.Exporters.Zabbix.Enabled || cfg.Exporters.Zabbix.Host != "pve-node" {
		t.Fatalf("zabbix config not loaded: %#v", cfg.Exporters.Zabbix)
	}
}

func TestValidateRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{"empty endpoint", func(c *Config) { c.Endpoint = "" }},
		{"bad api version", func(c *Config) { c.APIVersion = "6.0.0" }},
		{"bad log level", func(c *Config) { c.LogLevel = "trace" }},
		{"missing zabbix host", func(c *Config) { c.Exporters.Zabbix = ZabbixConfig{Enabled: true, Server: "x:10051"} }},
		{"bad http url", func(c *Config) { c.Exporters.HTTP = HTTPConfig{Enabled: true, URL: "ftp://x"} }},
		{"cert without key", func(c *Config) { c.TLS.CertFile = "cert.pem" }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Default()
			tc.mutate(&cfg)
			if err := cfg.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestExampleConfigIsValid(t *testing.T) {
	path := filepath.Join("..", "..", "examples", "config.json")
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("example config is invalid: %v", err)
	}
	if cfg.Exporters.Zabbix.Server != "127.0.0.1:10051" {
		t.Fatalf("unexpected zabbix server in example: %s", cfg.Exporters.Zabbix.Server)
	}
}

func TestTokenFromFileAndEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("secret-from-file\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := AuthConfig{TokenFile: path}
	token, err := auth.Token()
	if err != nil || token != "secret-from-file" {
		t.Fatalf("file token = %q, %v", token, err)
	}

	auth = AuthConfig{TokenEnv: "OTEX_PODMAN_TEST_TOKEN"}
	t.Setenv("OTEX_PODMAN_TEST_TOKEN", "secret-from-env")
	token, err = auth.Token()
	if err != nil || token != "secret-from-env" {
		t.Fatalf("env token = %q, %v", token, err)
	}
}
