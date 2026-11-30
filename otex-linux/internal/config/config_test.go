package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaultIsValidAndSafe(t *testing.T) {
	cfg := Default()
	if err := cfg.Validate(); err != nil {
		t.Fatalf("default config must be valid: %v", err)
	}
	if cfg.Exporters.Zabbix.Enabled || cfg.Exporters.HTTP.Enabled || cfg.Exporters.OTLP.Enabled {
		t.Fatal("no network exporter may be enabled by default")
	}
}

func TestLoadAppliesEnvironmentOverrides(t *testing.T) {
	t.Setenv("OTEX_LINUX_HOST", "rhel-node")
	t.Setenv("OTEX_LINUX_INTERVAL_SECONDS", "30")
	t.Setenv("OTEX_LINUX_ZABBIX_ENABLED", "true")
	t.Setenv("OTEX_LINUX_ZABBIX_HOST", "rhel-node")
	cfg, err := Load("")
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HostName != "rhel-node" || cfg.Interval.Seconds() != 30 || !cfg.Exporters.Zabbix.Enabled {
		t.Fatalf("environment overrides were not applied: %#v", cfg)
	}
}

func TestLoadFromFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	content := `{"host_name":"fixture-host","interval_seconds":15,"exporters":{"http":{"enabled":true,"url":"https://collector.example.test/ingest"}}}`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HostName != "fixture-host" || cfg.Interval.Seconds() != 15 || !cfg.Exporters.HTTP.Enabled {
		t.Fatalf("unexpected config: %#v", cfg)
	}
}

func TestValidateRejectsInsecureAndInvalidValues(t *testing.T) {
	cfg := Default()
	cfg.Exporters.HTTP.Enabled = true
	cfg.Exporters.HTTP.URL = "ftp://example.test"
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid http scheme to be rejected")
	}
	cfg = Default()
	cfg.Limits.Processes = 0
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected invalid process limit to be rejected")
	}
}
