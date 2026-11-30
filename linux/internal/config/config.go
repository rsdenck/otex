// Package config loads and validates the external configuration of
// otex-linux. No credentials are stored in the configuration document.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	sdkconfig "github.com/rsdenck/otex/sdk/go/config"
)

// Config is the complete runtime configuration. Roots are configurable so
// tests can run against fixtures without touching the host filesystem.
type Config struct {
	HostName        string                    `json:"host_name"`
	Interval        time.Duration             `json:"-"`
	IntervalSeconds int                       `json:"interval_seconds"`
	ProcRoot        string                    `json:"proc_root"`
	SysRoot         string                    `json:"sys_root"`
	EtcRoot         string                    `json:"etc_root"`
	RunRoot         string                    `json:"run_root"`
	Collectors      CollectorConfig           `json:"collectors"`
	Limits          LimitConfig               `json:"limits"`
	Exporters       sdkconfig.ExportersConfig `json:"exporters"`
	LogLevel        string                    `json:"log_level"`
}

// CollectorConfig enables independent Linux collectors.
type CollectorConfig struct {
	OS              bool `json:"os"`
	CPU             bool `json:"cpu"`
	Memory          bool `json:"memory"`
	Load            bool `json:"load"`
	Processes       bool `json:"processes"`
	Network         bool `json:"network"`
	Block           bool `json:"block"`
	Filesystems     bool `json:"filesystems"`
	Cgroup          bool `json:"cgroup"`
	Systemd         bool `json:"systemd"`
	Security        bool `json:"security"`
	Entropy         bool `json:"entropy"`
	FileDescriptors bool `json:"file_descriptors"`
}

// LimitConfig bounds cardinality and API/filesystem load.
type LimitConfig struct {
	Processes  int `json:"processes"`
	Interfaces int `json:"interfaces"`
	Mounts     int `json:"mounts"`
	LogTail    int `json:"log_tail_lines"`
}

// Default returns a safe configuration. No exporter is enabled by default.
func Default() Config {
	return Config{
		HostName: "linux-host",
		Interval: 60 * time.Second,
		ProcRoot: "/proc", SysRoot: "/sys", EtcRoot: "/etc", RunRoot: "/run",
		Collectors: CollectorConfig{
			OS: true, CPU: true, Memory: true, Load: true, Processes: true,
			Network: true, Block: true, Filesystems: true, Cgroup: true,
			Systemd: true, Security: true, Entropy: true, FileDescriptors: true,
		},
		Limits: LimitConfig{Processes: 50, Interfaces: 100, Mounts: 200, LogTail: 100},
		Exporters: sdkconfig.ExportersConfig{
			Zabbix:     sdkconfig.ZabbixConfig{Server: "127.0.0.1:10051", BatchSize: 100},
			JSON:       sdkconfig.JSONConfig{Path: "stdout"},
			Prometheus: sdkconfig.PrometheusConfig{Listen: "127.0.0.1:9100", Path: "/metrics"},
		},
		LogLevel: "info",
	}
}

// Load reads JSON config, applies environment overrides and validates it.
func Load(path string) (Config, error) {
	cfg := Default()
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return Config{}, fmt.Errorf("read config %s: %w", path, err)
		}
		if err := json.Unmarshal(data, &cfg); err != nil {
			return Config{}, fmt.Errorf("parse config %s: %w", path, err)
		}
	}
	applyEnv(&cfg)
	if cfg.IntervalSeconds > 0 {
		cfg.Interval = time.Duration(cfg.IntervalSeconds) * time.Second
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func applyEnv(cfg *Config) {
	overrideString("OTEX_LINUX_HOST", &cfg.HostName)
	overrideString("OTEX_LINUX_PROC_ROOT", &cfg.ProcRoot)
	overrideString("OTEX_LINUX_SYS_ROOT", &cfg.SysRoot)
	overrideString("OTEX_LINUX_ETC_ROOT", &cfg.EtcRoot)
	overrideString("OTEX_LINUX_RUN_ROOT", &cfg.RunRoot)
	overrideString("OTEX_LINUX_LOG_LEVEL", &cfg.LogLevel)
	overrideInt("OTEX_LINUX_INTERVAL_SECONDS", &cfg.IntervalSeconds)
	overrideString("OTEX_LINUX_ZABBIX_SERVER", &cfg.Exporters.Zabbix.Server)
	overrideString("OTEX_LINUX_ZABBIX_HOST", &cfg.Exporters.Zabbix.Host)
	overrideBool("OTEX_LINUX_ZABBIX_ENABLED", &cfg.Exporters.Zabbix.Enabled)
}

func overrideString(key string, target *string) {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		*target = value
	}
}

func overrideInt(key string, target *int) {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.Atoi(value); err == nil {
			*target = parsed
		}
	}
}

func overrideBool(key string, target *bool) {
	if value, ok := os.LookupEnv(key); ok {
		if parsed, err := strconv.ParseBool(value); err == nil {
			*target = parsed
		}
	}
}

// Validate checks configuration consistency without reading telemetry sources.
func (c Config) Validate() error {
	if strings.TrimSpace(c.HostName) == "" {
		return errors.New("host_name is required")
	}
	if c.Interval <= 0 {
		return errors.New("interval_seconds must be positive")
	}
	for name, root := range map[string]string{"proc_root": c.ProcRoot, "sys_root": c.SysRoot, "etc_root": c.EtcRoot, "run_root": c.RunRoot} {
		if strings.TrimSpace(root) == "" {
			return fmt.Errorf("%s is required", name)
		}
	}
	if c.Limits.Processes < 1 || c.Limits.Interfaces < 1 || c.Limits.Mounts < 1 || c.Limits.LogTail < 0 {
		return errors.New("limit values are invalid")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log_level %q", c.LogLevel)
	}
	if c.Exporters.Zabbix.Enabled {
		if strings.TrimSpace(c.Exporters.Zabbix.Server) == "" || strings.TrimSpace(c.Exporters.Zabbix.Host) == "" {
			return errors.New("zabbix.server and zabbix.host are required when the adapter is enabled")
		}
		if c.Exporters.Zabbix.BatchSize < 1 {
			return errors.New("zabbix.batch_size must be positive")
		}
	}
	if c.Exporters.HTTP.Enabled && !strings.HasPrefix(c.Exporters.HTTP.URL, "http://") && !strings.HasPrefix(c.Exporters.HTTP.URL, "https://") {
		return errors.New("http.url must use http:// or https://")
	}
	validateOTLP := func(name, endpoint string, enabled bool) error {
		if enabled && !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
			return fmt.Errorf("%s.endpoint must use http:// or https://", name)
		}
		return nil
	}
	if err := validateOTLP("otlp", c.Exporters.OTLP.Endpoint, c.Exporters.OTLP.Enabled); err != nil {
		return err
	}
	if err := validateOTLP("otlp_logs", c.Exporters.OTLPLogs.Endpoint, c.Exporters.OTLPLogs.Enabled); err != nil {
		return err
	}
	if err := validateOTLP("otlp_traces", c.Exporters.OTLPTraces.Endpoint, c.Exporters.OTLPTraces.Enabled); err != nil {
		return err
	}
	return nil
}
