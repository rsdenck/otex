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
	if cfg.Auth.TokenEnv != "OTEX_PROXMOX_VE_API_TOKEN" {
		t.Fatalf("unexpected token env reference: %q", cfg.Auth.TokenEnv)
	}
}

func TestLoadJSONAndEnvironmentOverrides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	document := `{
  "endpoint": "https://pve.example:8006",
  "interval_seconds": 5,
  "timeout_seconds": 3,
  "exporters": {"zabbix": {"enabled": true, "host": "pve-node"}}
}`
	if err := os.WriteFile(path, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OTEX_PROXMOX_VE_ZABBIX_SERVER", "zabbix.example:10051")
	t.Setenv("OTEX_PROXMOX_VE_MAX_NODES", "7")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Endpoint != "https://pve.example:8006" || cfg.APIBase != "/api2/json" {
		t.Fatalf("unexpected endpoint/api_base: %q/%q", cfg.Endpoint, cfg.APIBase)
	}
	if cfg.Interval != 5*time.Second || cfg.Timeout != 3*time.Second {
		t.Fatalf("durations not materialised: %s/%s", cfg.Interval, cfg.Timeout)
	}
	if cfg.Exporters.Zabbix.Server != "zabbix.example:10051" || cfg.Collectors.MaxNodes != 7 {
		t.Fatalf("env overrides failed: %#v", cfg)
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
		{"bad endpoint scheme", func(c *Config) { c.Endpoint = "ftp://pve" }},
		{"bad api base", func(c *Config) { c.APIBase = "api2/json" }},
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
	if cfg.Auth.TokenEnv != "OTEX_PROXMOX_VE_API_TOKEN" {
		t.Fatalf("example must not contain a token value: %q", cfg.Auth.TokenEnv)
	}
}

func TestTokenFromFileAndEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token")
	if err := os.WriteFile(path, []byte("PVEAPIToken=unit@pve!unitid=fromfile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	auth := AuthConfig{TokenFile: path}
	token, err := auth.Token()
	if err != nil || token != "PVEAPIToken=unit@pve!unitid=fromfile" {
		t.Fatalf("file token = %q, %v", token, err)
	}

	auth = AuthConfig{TokenEnv: "OTEX_PROXMOX_VE_TEST_TOKEN"}
	t.Setenv("OTEX_PROXMOX_VE_TEST_TOKEN", "PVEAPIToken=unit@pve!unitid=fromenv")
	token, err = auth.Token()
	if err != nil || token != "PVEAPIToken=unit@pve!unitid=fromenv" {
		t.Fatalf("env token = %q, %v", token, err)
	}
}
