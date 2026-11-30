// Package config loads and validates the external configuration of
// otex-proxmox-pbs. Credential values are read from environment variables or
// files, never from the configuration document itself.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	sdkconfig "github.com/rsdenck/otex/sdk/go/config"
)

// Config is the complete runtime configuration.
type Config struct {
	Endpoint    string          `json:"endpoint"`
	APIRoot     string          `json:"api_root"`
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

// AuthConfig intentionally stores only references to credentials. It never
// stores a token value and its String representation is deliberately absent.
type AuthConfig struct {
	TokenEnv  string `json:"token_env"`
	TokenFile string `json:"token_file"`
}

// CollectorConfig enables or disables each independent collector. Every
// collector is optional so operators can trade coverage for API load.
type CollectorConfig struct {
	Version         bool `json:"version"`
	Datastores      bool `json:"datastores"`
	DatastoreStatus bool `json:"datastore_status"`
	Namespaces      bool `json:"namespaces"`
	Groups          bool `json:"groups"`
	Snapshots       bool `json:"snapshots"`
	Chunks          bool `json:"chunks"`
	Tasks           bool `json:"tasks"`
	Nodes           bool `json:"nodes"`
	NodeStatus      bool `json:"node_status"`
	Disks           bool `json:"disks"`
	Network         bool `json:"network"`
	Services        bool `json:"services"`
	Access          bool `json:"access"`
	Certificates    bool `json:"certificates"`
	Config          bool `json:"config"`
	Subscription    bool `json:"subscription"`
	Metrics         bool `json:"metrics"`
	Remotes         bool `json:"remotes"`
	SyncJobs        bool `json:"sync_jobs"`
	VerifyJobs      bool `json:"verify_jobs"`
	Tape            bool `json:"tape"`

	MaxDatastores            int `json:"max_datastores"`
	MaxNamespaces            int `json:"max_namespaces"`
	MaxGroupsPerDatastore    int `json:"max_groups_per_datastore"`
	MaxSnapshotsPerDatastore int `json:"max_snapshots_per_datastore"`
	MaxTasks                 int `json:"max_tasks"`
	MaxItemsPerEndpoint      int `json:"max_items_per_endpoint"`
}

// FilterConfig keeps discovery cardinality bounded.
type FilterConfig struct {
	DatastoreInclude string `json:"datastore_include"`
	DatastoreExclude string `json:"datastore_exclude"`
	NodeInclude      string `json:"node_include"`
	NodeExclude      string `json:"node_exclude"`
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
		Endpoint: "https://127.0.0.1:8007",
		APIRoot:  "/api2/json",
		Interval: 60 * time.Second,
		Timeout:  10 * time.Second,
		CacheTTL: 30 * time.Second,
		Retry:    RetryConfig{MaxAttempts: 3, InitialBackoff: 200, MaxBackoff: 5000},
		Auth:     AuthConfig{TokenEnv: "OTEX_PROXMOX_PBS_API_TOKEN"},
		Collectors: CollectorConfig{
			Version: true, Datastores: true, DatastoreStatus: true, Namespaces: true,
			Groups: true, Snapshots: true, Chunks: true, Tasks: true, Nodes: true,
			NodeStatus: true, Disks: true, Network: true, Services: true,
			Access: true, Certificates: true, Config: true, Subscription: true,
			Metrics: true, Remotes: true, SyncJobs: true, VerifyJobs: true, Tape: true,
			MaxDatastores: 100, MaxNamespaces: 50, MaxGroupsPerDatastore: 100,
			MaxSnapshotsPerDatastore: 200, MaxTasks: 200, MaxItemsPerEndpoint: 200,
		},
		Filters: FilterConfig{
			DatastoreInclude: ".*", NodeInclude: ".*",
		},
		Exporters: ExportersConfig{
			Zabbix:     ZabbixConfig{Server: "127.0.0.1:10051", BatchSize: 100},
			JSON:       JSONConfig{Path: "stdout"},
			Prometheus: PrometheusConfig{Listen: "127.0.0.1:9099", Path: "/metrics"},
		},
		LogLevel: "info",
		HostName: "proxmox-pbs",
	}
}

// Load reads a JSON config file, applies defaults and environment overrides,
// then validates the result. An empty path returns defaults.
func Load(path string) (Config, error) {
	cfg := Default()
	if path != "" {
		data, err := os.ReadFile(filepath.Clean(path))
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
	overrideString("OTEX_PROXMOX_PBS_ENDPOINT", &c.Endpoint)
	overrideString("OTEX_PROXMOX_PBS_API_ROOT", &c.APIRoot)
	overrideString("OTEX_PROXMOX_PBS_HOST", &c.HostName)
	overrideString("OTEX_PROXMOX_PBS_LOG_LEVEL", &c.LogLevel)
	overrideString("OTEX_PROXMOX_PBS_ZABBIX_SERVER", &c.Exporters.Zabbix.Server)
	overrideBool("OTEX_PROXMOX_PBS_ZABBIX_ENABLED", &c.Exporters.Zabbix.Enabled)
	overrideString("OTEX_PROXMOX_PBS_TOKEN_ENV", &c.Auth.TokenEnv)
	overrideString("OTEX_PROXMOX_PBS_TOKEN_FILE", &c.Auth.TokenFile)
	overrideInt("OTEX_PROXMOX_PBS_INTERVAL_SECONDS", &c.IntervalRaw)
	overrideInt("OTEX_PROXMOX_PBS_TIMEOUT_SECONDS", &c.TimeoutRaw)
	overrideInt("OTEX_PROXMOX_PBS_CACHE_TTL_SECONDS", &c.CacheTTLRaw)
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

// Validate checks configuration consistency without contacting PBS.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return errors.New("endpoint is required")
	}
	if !strings.HasPrefix(c.Endpoint, "https://") && !strings.HasPrefix(c.Endpoint, "http://") {
		return errors.New("endpoint must use https:// or http://")
	}
	if !strings.HasPrefix(c.APIRoot, "/") || strings.ContainsAny(c.APIRoot, "?#") {
		return errors.New("api_root must be an absolute path without query or fragment")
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
	limits := []int{
		c.Collectors.MaxDatastores, c.Collectors.MaxNamespaces,
		c.Collectors.MaxGroupsPerDatastore, c.Collectors.MaxSnapshotsPerDatastore,
		c.Collectors.MaxTasks, c.Collectors.MaxItemsPerEndpoint,
	}
	for _, limit := range limits {
		if limit < 1 {
			return errors.New("collector limits must be positive")
		}
	}
	switch c.LogLevel {
	case "debug", "info", "warn", "error":
	default:
		return fmt.Errorf("invalid log_level %q", c.LogLevel)
	}
	for name, pattern := range map[string]string{
		"datastore_include": c.Filters.DatastoreInclude,
		"datastore_exclude": c.Filters.DatastoreExclude,
		"node_include":      c.Filters.NodeInclude,
		"node_exclude":      c.Filters.NodeExclude,
	} {
		if pattern == "" {
			continue
		}
		if _, err := regexp.Compile(pattern); err != nil {
			return fmt.Errorf("invalid filters.%s: %w", name, err)
		}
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
// file. The value is never included in an error message.
func (c AuthConfig) Token() (string, error) {
	if c.TokenFile != "" {
		data, err := os.ReadFile(filepath.Clean(c.TokenFile))
		if err != nil {
			return "", errors.New("read token file failed")
		}
		return strings.TrimSpace(string(data)), nil
	}
	if c.TokenEnv == "" {
		return "", nil
	}
	return strings.TrimSpace(os.Getenv(c.TokenEnv)), nil
}

// Source returns credential metadata only: env, file or none. It never
// returns a token value or a token identifier.
func (c AuthConfig) Source() string {
	if c.TokenFile != "" {
		return "file"
	}
	if c.TokenEnv != "" {
		return "env"
	}
	return "none"
}
