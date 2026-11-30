// Package config loads and validates the external configuration of
// otex-podman. Secrets are read from environment variables or files, never
// from the configuration document itself.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	sdkconfig "github.com/rsdenck/otex/sdk/go/config"
)

// Config is the complete runtime configuration.
type Config struct {
	Endpoint    string          `json:"endpoint"`
	APIVersion  string          `json:"api_version"`
	Interval    time.Duration   `json:"-"`
	IntervalRaw int             `json:"interval_seconds"`
	Timeout     time.Duration   `json:"-"`
	TimeoutRaw  int             `json:"timeout_seconds"`
	CacheTTL    time.Duration   `json:"-"`
	CacheTTLRaw int             `json:"cache_ttl_seconds"`
	Retry       RetryConfig     `json:"retry"`
	TLS         TLSConfig       `json:"tls"`
	Auth        AuthConfig      `json:"auth"`
	Collectors  CollectorConfig `json:"collectors"`
	Filters     FilterConfig    `json:"filters"`
	Exporters   ExportersConfig `json:"exporters"`
	LogLevel    string          `json:"log_level"`
	HostName    string          `json:"host_name"`
}

// RetryConfig controls HTTP retries with exponential backoff and jitter.
type RetryConfig struct {
	MaxAttempts    int `json:"max_attempts"`
	InitialBackoff int `json:"initial_backoff_ms"`
	MaxBackoff     int `json:"max_backoff_ms"`
}

// TLSConfig configures certificate validation. InsecureSkipVerify defaults to
// false and must be explicitly enabled by the operator.
type TLSConfig struct {
	CAFile             string `json:"ca_file"`
	CertFile           string `json:"cert_file"`
	KeyFile            string `json:"key_file"`
	InsecureSkipVerify bool   `json:"insecure_skip_verify"`
	MinVersion         string `json:"min_version"`
}

// AuthConfig intentionally stores only references to secrets.
type AuthConfig struct {
	TokenEnv  string `json:"token_env"`
	TokenFile string `json:"token_file"`
}

// CollectorConfig enables or disables each independent collector. Every
// collector is optional so operators can trade coverage for API load.
type CollectorConfig struct {
	Info             bool `json:"info"`
	Version          bool `json:"version"`
	Containers       bool `json:"containers"`
	Stats            bool `json:"stats"`
	Inspect          bool `json:"inspect"`
	ContainerStats   bool `json:"container_stats"`
	ContainerLogs    bool `json:"container_logs"`
	ContainerTop     bool `json:"container_top"`
	ContainerChanges bool `json:"container_changes"`
	Pods             bool `json:"pods"`
	PodInspect       bool `json:"pod_inspect"`
	PodStats         bool `json:"pod_stats"`
	PodTop           bool `json:"pod_top"`
	Images           bool `json:"images"`
	ImageInspect     bool `json:"image_inspect"`
	ImageHistory     bool `json:"image_history"`
	Volumes          bool `json:"volumes"`
	VolumeInspect    bool `json:"volume_inspect"`
	Networks         bool `json:"networks"`
	NetworkInspect   bool `json:"network_inspect"`
	SystemDF         bool `json:"system_df"`
	Events           bool `json:"events"`
	Secrets          bool `json:"secrets"`
	Configs          bool `json:"configs"`
	HostProc         bool `json:"host_proc"`
	InspectMax       int  `json:"inspect_max_per_cycle"`
	LogTail          int  `json:"log_tail_lines"`
	LogMaxBytes      int  `json:"log_max_bytes"`
	TopPids          int  `json:"top_pids"`
	EventLookback    int  `json:"event_lookback_seconds"`
}

// FilterConfig keeps discovery cardinality bounded.
type FilterConfig struct {
	ContainerNameInclude string `json:"container_name_include"`
	ContainerNameExclude string `json:"container_name_exclude"`
	PodNameInclude       string `json:"pod_name_include"`
	PodNameExclude       string `json:"pod_name_exclude"`
}

// Exporter configuration is defined once in the shared Go SDK. Aliases keep
// module-specific code and tests readable while avoiding duplicate adapters.
type (
	ExportersConfig  = sdkconfig.ExportersConfig
	ZabbixConfig     = sdkconfig.ZabbixConfig
	JSONConfig       = sdkconfig.JSONConfig
	HTTPConfig       = sdkconfig.HTTPConfig
	PrometheusConfig = sdkconfig.PrometheusConfig
	OTLPConfig       = sdkconfig.OTLPConfig
)

// Default returns a safe, non-destructive configuration. No exporter is
// enabled by default, so the exporter cannot accidentally send data.
func Default() Config {
	return Config{
		Endpoint:   "unix:///run/podman/podman.sock",
		APIVersion: "v6.0.0",
		Interval:   60 * time.Second,
		Timeout:    10 * time.Second,
		CacheTTL:   30 * time.Second,
		Retry:      RetryConfig{MaxAttempts: 3, InitialBackoff: 200, MaxBackoff: 5000},
		Auth:       AuthConfig{TokenEnv: "OTEX_PODMAN_TOKEN"},
		Collectors: CollectorConfig{
			Info: true, Version: true, Containers: true, Stats: true, Inspect: true,
			ContainerStats: true, ContainerLogs: false, ContainerTop: true, ContainerChanges: true,
			Pods: true, PodInspect: true, PodStats: true, PodTop: true,
			Images: true, ImageInspect: true, ImageHistory: false,
			Volumes: true, VolumeInspect: true,
			Networks: true, NetworkInspect: true,
			SystemDF: true, Events: true, Secrets: true, Configs: true,
			HostProc: true, InspectMax: 50, LogTail: 100, LogMaxBytes: 1 << 20,
			TopPids: 10, EventLookback: 300,
		},
		Filters: FilterConfig{
			ContainerNameInclude: ".*",
			PodNameInclude:       ".*",
		},
		Exporters: ExportersConfig{
			Zabbix:     ZabbixConfig{Server: "127.0.0.1:10051", BatchSize: 100},
			JSON:       JSONConfig{Path: "stdout"},
			Prometheus: PrometheusConfig{Listen: "127.0.0.1:9099", Path: "/metrics"},
		},
		LogLevel: "info",
		HostName: "podman-host",
	}
}

// Load reads a JSON config file, applies defaults and environment overrides,
// then validates the result. An empty path returns defaults.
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
	cfg.applyEnv()
	cfg.materializeDurations()
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c *Config) materializeDurations() {
	if c.IntervalRaw > 0 {
		c.Interval = time.Duration(c.IntervalRaw) * time.Second
	}
	if c.TimeoutRaw > 0 {
		c.Timeout = time.Duration(c.TimeoutRaw) * time.Second
	}
	if c.CacheTTLRaw > 0 {
		c.CacheTTL = time.Duration(c.CacheTTLRaw) * time.Second
	}
}

func (c *Config) applyEnv() {
	overrideString("OTEX_PODMAN_ENDPOINT", &c.Endpoint)
	overrideString("OTEX_PODMAN_API_VERSION", &c.APIVersion)
	overrideString("OTEX_PODMAN_HOST", &c.HostName)
	overrideString("OTEX_PODMAN_LOG_LEVEL", &c.LogLevel)
	overrideString("OTEX_PODMAN_ZABBIX_SERVER", &c.Exporters.Zabbix.Server)
	overrideBool("OTEX_PODMAN_ZABBIX_ENABLED", &c.Exporters.Zabbix.Enabled)
	overrideString("OTEX_PODMAN_TOKEN_ENV", &c.Auth.TokenEnv)
	overrideString("OTEX_PODMAN_TOKEN_FILE", &c.Auth.TokenFile)
	overrideInt("OTEX_PODMAN_INTERVAL_SECONDS", &c.IntervalRaw)
	overrideInt("OTEX_PODMAN_TIMEOUT_SECONDS", &c.TimeoutRaw)
	overrideInt("OTEX_PODMAN_LOG_TAIL", &c.Collectors.LogTail)
	overrideInt("OTEX_PODMAN_LOG_MAX_BYTES", &c.Collectors.LogMaxBytes)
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

// Validate checks configuration consistency without contacting Podman.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return errors.New("endpoint is required")
	}
	if !strings.HasPrefix(c.APIVersion, "v") {
		return fmt.Errorf("api_version must start with 'v', got %q", c.APIVersion)
	}
	if c.Interval <= 0 || c.Timeout <= 0 {
		return errors.New("interval_seconds and timeout_seconds must be positive")
	}
	if c.CacheTTL < 0 {
		return errors.New("cache_ttl_seconds cannot be negative")
	}
	if c.Retry.MaxAttempts < 1 || c.Retry.InitialBackoff < 0 || c.Retry.MaxBackoff < c.Retry.InitialBackoff {
		return errors.New("retry settings are invalid")
	}
	if c.Collectors.InspectMax < 1 || c.Collectors.TopPids < 1 || c.Collectors.LogMaxBytes < 1 || c.Collectors.EventLookback < 1 {
		return errors.New("collector limits must be positive")
	}
	if c.Collectors.LogTail < 0 {
		return errors.New("collectors.log_tail_lines cannot be negative")
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log_level %q", c.LogLevel)
	}
	if c.Exporters.Zabbix.Enabled {
		if strings.TrimSpace(c.Exporters.Zabbix.Server) == "" {
			return errors.New("zabbix.server is required when Zabbix exporter is enabled")
		}
		if strings.TrimSpace(c.Exporters.Zabbix.Host) == "" {
			return errors.New("zabbix.host is required when Zabbix exporter is enabled")
		}
		if c.Exporters.Zabbix.BatchSize < 1 {
			return errors.New("zabbix.batch_size must be positive")
		}
	}
	if c.Exporters.HTTP.Enabled && !strings.HasPrefix(c.Exporters.HTTP.URL, "http://") && !strings.HasPrefix(c.Exporters.HTTP.URL, "https://") {
		return errors.New("http.url must use http:// or https://")
	}
	validateOTLP := func(name, endpoint string, enabled bool) error {
		if !enabled {
			return nil
		}
		if !strings.HasPrefix(endpoint, "http://") && !strings.HasPrefix(endpoint, "https://") {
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
	if c.Exporters.Prometheus.Enabled && strings.TrimSpace(c.Exporters.Prometheus.Listen) == "" {
		return errors.New("prometheus.listen is required when Prometheus exporter is enabled")
	}
	if c.TLS.CertFile != "" && c.TLS.KeyFile == "" {
		return errors.New("tls.key_file is required when tls.cert_file is set")
	}
	return nil
}

// Token resolves the API token from the configured environment variable or
// file. It returns an empty token when Podman API authentication is not used.
func (c AuthConfig) Token() (string, error) {
	if c.TokenFile != "" {
		data, err := os.ReadFile(filepath.Clean(c.TokenFile))
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		return strings.TrimSpace(string(data)), nil
	}
	if c.TokenEnv == "" {
		return "", nil
	}
	return strings.TrimSpace(os.Getenv(c.TokenEnv)), nil
}
