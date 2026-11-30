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

// CollectorConfig enables or disables each independent collector.
type CollectorConfig struct {
	Info       bool `json:"info"`
	Containers bool `json:"containers"`
	Stats      bool `json:"stats"`
	Inspect    bool `json:"inspect"`
	Pods       bool `json:"pods"`
	Images     bool `json:"images"`
	Volumes    bool `json:"volumes"`
	Networks   bool `json:"networks"`
	SystemDF   bool `json:"system_df"`
	HostProc   bool `json:"host_proc"`
	InspectMax int  `json:"inspect_max_per_cycle"`
}

// FilterConfig keeps discovery cardinality bounded.
type FilterConfig struct {
	ContainerNameInclude string `json:"container_name_include"`
	ContainerNameExclude string `json:"container_name_exclude"`
	PodNameInclude       string `json:"pod_name_include"`
	PodNameExclude       string `json:"pod_name_exclude"`
}

// ExportersConfig groups all supported output adapters.
type ExportersConfig struct {
	Zabbix     ZabbixConfig     `json:"zabbix"`
	JSON       JSONConfig       `json:"json"`
	HTTP       HTTPConfig       `json:"http"`
	Prometheus PrometheusConfig `json:"prometheus"`
	OTLP       OTLPConfig       `json:"otlp"`
}

// ZabbixConfig selects the pure-Go Zabbix sender adapter.
type ZabbixConfig struct {
	Enabled     bool   `json:"enabled"`
	Server      string `json:"server"`
	Host        string `json:"host"`
	TLS         bool   `json:"tls"`
	TLSCAFile   string `json:"tls_ca_file"`
	TLSInsecure bool   `json:"tls_insecure_skip_verify"`
	BatchSize   int    `json:"batch_size"`
}

// JSONConfig writes the normalized batch as JSON to stdout or a file.
type JSONConfig struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
}

// HTTPConfig posts the normalized batch to an HTTP/JSON endpoint.
type HTTPConfig struct {
	Enabled bool              `json:"enabled"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// PrometheusConfig exposes a Prometheus text endpoint.
type PrometheusConfig struct {
	Enabled bool   `json:"enabled"`
	Listen  string `json:"listen"`
	Path    string `json:"path"`
}

// OTLPConfig posts OTLP/HTTP JSON metrics to a collector.
type OTLPConfig struct {
	Enabled  bool              `json:"enabled"`
	Endpoint string            `json:"endpoint"`
	Headers  map[string]string `json:"headers"`
}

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
			Info: true, Containers: true, Stats: true, Inspect: true,
			Pods: true, Images: true, Volumes: true, Networks: true,
			SystemDF: true, HostProc: true, InspectMax: 50,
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
	if c.Exporters.OTLP.Enabled && !strings.HasPrefix(c.Exporters.OTLP.Endpoint, "http://") && !strings.HasPrefix(c.Exporters.OTLP.Endpoint, "https://") {
		return errors.New("otlp.endpoint must use http:// or https://")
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
