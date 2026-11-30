// Package config loads and validates the external configuration of
// otex-proxmox-ve. Secrets are read from environment variables or files, never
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
	APIBase     string          `json:"api_base"`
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

// AuthConfig intentionally stores only references to secrets. The resolved
// value is the complete PVE API token header, never a field in the JSON file.
type AuthConfig struct {
	TokenEnv  string `json:"token_env"`
	TokenFile string `json:"token_file"`
}

// CollectorConfig enables or disables each independent PVE API collector.
type CollectorConfig struct {
	Version          bool `json:"version"`
	ClusterStatus    bool `json:"cluster_status"`
	ClusterResources bool `json:"cluster_resources"`
	Nodes            bool `json:"nodes"`
	NodeStatus       bool `json:"node_status"`
	QEMU             bool `json:"qemu"`
	QEMUStatus       bool `json:"qemu_status"`
	QEMUConfig       bool `json:"qemu_config"`
	QEMUSnapshots    bool `json:"qemu_snapshots"`
	LXC              bool `json:"lxc"`
	LXCStatus        bool `json:"lxc_status"`
	LXCConfig        bool `json:"lxc_config"`
	LXCSnapshots     bool `json:"lxc_snapshots"`
	NodeDisks        bool `json:"node_disks"`
	NodeNetwork      bool `json:"node_network"`
	NodeStorage      bool `json:"node_storage"`
	StorageContent   bool `json:"storage_content"`
	Tasks            bool `json:"tasks"`
	Backups          bool `json:"backups"`
	HA               bool `json:"ha"`
	Firewall         bool `json:"firewall"`
	Access           bool `json:"access"`
	ACL              bool `json:"acl"`
	Certificates     bool `json:"certificates"`
	ACME             bool `json:"acme"`
	MetricServers    bool `json:"metric_servers"`
	ClusterOptions   bool `json:"cluster_options"`
	Subscription     bool `json:"subscription"`
	Replication      bool `json:"replication"`
	MaxNodes         int  `json:"max_nodes_per_cycle"`
	MaxGuests        int  `json:"max_guests_per_cycle"`
	MaxTasks         int  `json:"max_tasks_per_cycle"`
	BackupLookback   int  `json:"backup_lookback_seconds"`
}

// FilterConfig keeps discovery cardinality bounded.
type FilterConfig struct {
	NodeInclude      string `json:"node_name_include"`
	NodeExclude      string `json:"node_name_exclude"`
	GuestNameInclude string `json:"guest_name_include"`
	GuestNameExclude string `json:"guest_name_exclude"`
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

// Default returns a safe configuration. No exporter is enabled by default so
// the exporter cannot accidentally send data. TLS verification is on.
func Default() Config {
	return Config{
		Endpoint: "https://127.0.0.1:8006",
		APIBase:  "/api2/json",
		Interval: 60 * time.Second,
		Timeout:  10 * time.Second,
		CacheTTL: 30 * time.Second,
		Retry:    RetryConfig{MaxAttempts: 3, InitialBackoff: 200, MaxBackoff: 5000},
		Auth:     AuthConfig{TokenEnv: "OTEX_PROXMOX_VE_API_TOKEN"},
		Collectors: CollectorConfig{
			Version: true, ClusterStatus: true, ClusterResources: true,
			Nodes: true, NodeStatus: true,
			QEMU: true, QEMUStatus: true, QEMUConfig: true, QEMUSnapshots: false,
			LXC: true, LXCStatus: true, LXCConfig: true, LXCSnapshots: false,
			NodeDisks: true, NodeNetwork: true, NodeStorage: true,
			StorageContent: false, Tasks: true, Backups: true,
			HA: true, Firewall: true, Access: true, ACL: true,
			Certificates: true, ACME: true, MetricServers: true,
			ClusterOptions: true, Subscription: true, Replication: true,
			MaxNodes: 20, MaxGuests: 100, MaxTasks: 100, BackupLookback: 86400,
		},
		Filters: FilterConfig{NodeInclude: ".*", GuestNameInclude: ".*"},
		Exporters: ExportersConfig{
			Zabbix:     ZabbixConfig{Server: "127.0.0.1:10051", BatchSize: 100},
			JSON:       JSONConfig{Path: "stdout"},
			Prometheus: PrometheusConfig{Listen: "127.0.0.1:9099", Path: "/metrics"},
		},
		LogLevel: "info",
		HostName: "proxmox-ve",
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
	overrideString("OTEX_PROXMOX_VE_ENDPOINT", &c.Endpoint)
	overrideString("OTEX_PROXMOX_VE_API_BASE", &c.APIBase)
	overrideString("OTEX_PROXMOX_VE_HOST", &c.HostName)
	overrideString("OTEX_PROXMOX_VE_LOG_LEVEL", &c.LogLevel)
	overrideString("OTEX_PROXMOX_VE_ZABBIX_SERVER", &c.Exporters.Zabbix.Server)
	overrideBool("OTEX_PROXMOX_VE_ZABBIX_ENABLED", &c.Exporters.Zabbix.Enabled)
	overrideString("OTEX_PROXMOX_VE_TOKEN_ENV", &c.Auth.TokenEnv)
	overrideString("OTEX_PROXMOX_VE_TOKEN_FILE", &c.Auth.TokenFile)
	overrideInt("OTEX_PROXMOX_VE_INTERVAL_SECONDS", &c.IntervalRaw)
	overrideInt("OTEX_PROXMOX_VE_TIMEOUT_SECONDS", &c.TimeoutRaw)
	overrideInt("OTEX_PROXMOX_VE_MAX_NODES", &c.Collectors.MaxNodes)
	overrideInt("OTEX_PROXMOX_VE_MAX_GUESTS", &c.Collectors.MaxGuests)
	overrideInt("OTEX_PROXMOX_VE_MAX_TASKS", &c.Collectors.MaxTasks)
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

// Validate checks configuration consistency without contacting Proxmox VE.
func (c Config) Validate() error {
	if strings.TrimSpace(c.Endpoint) == "" {
		return errors.New("endpoint is required")
	}
	if !strings.HasPrefix(c.Endpoint, "http://") && !strings.HasPrefix(c.Endpoint, "https://") {
		return errors.New("endpoint must use http:// or https://")
	}
	if !strings.HasPrefix(c.APIBase, "/") {
		return errors.New("api_base must start with '/'")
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
	if c.Collectors.MaxNodes < 1 || c.Collectors.MaxGuests < 1 || c.Collectors.MaxTasks < 1 || c.Collectors.BackupLookback < 0 {
		return errors.New("collector limits must be positive")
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

// Token resolves the complete PVE API token header from the configured
// environment variable or file. It returns an empty string when authentication
// is not configured. The value is never written to logs or exported metadata.
func (c AuthConfig) Token() (string, error) {
	var raw string
	if c.TokenFile != "" {
		data, err := os.ReadFile(filepath.Clean(c.TokenFile))
		if err != nil {
			return "", fmt.Errorf("read token file: %w", err)
		}
		raw = string(data)
	} else if c.TokenEnv != "" {
		raw = os.Getenv(c.TokenEnv)
	}
	return strings.TrimSpace(raw), nil
}
