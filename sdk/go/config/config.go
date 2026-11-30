// Package config defines exporter configuration shared by all OTEX Go modules.
// Module-specific configuration embeds ExportersConfig.
package config

// ExportersConfig groups all supported output adapters.
type ExportersConfig struct {
	Zabbix     ZabbixConfig     `json:"zabbix"`
	JSON       JSONConfig       `json:"json"`
	HTTP       HTTPConfig       `json:"http"`
	Prometheus PrometheusConfig `json:"prometheus"`
	OTLP       OTLPConfig       `json:"otlp"`
	OTLPLogs   OTLPConfig       `json:"otlp_logs"`
	OTLPTraces OTLPConfig       `json:"otlp_traces"`
}

// ZabbixConfig selects the pure-Go Zabbix APM sender adapter.
type ZabbixConfig struct {
	Enabled     bool   `json:"enabled"`
	Server      string `json:"server"`
	Host        string `json:"host"`
	TLS         bool   `json:"tls"`
	TLSCAFile   string `json:"tls_ca_file"`
	TLSInsecure bool   `json:"tls_insecure_skip_verify"`
	BatchSize   int    `json:"batch_size"`
}

// JSONConfig writes every signal as newline-delimited JSON.
type JSONConfig struct {
	Enabled bool   `json:"enabled"`
	Path    string `json:"path"`
	NDJSON  bool   `json:"ndjson"`
}

// HTTPConfig posts every signal as JSON to an HTTP endpoint.
type HTTPConfig struct {
	Enabled bool              `json:"enabled"`
	URL     string            `json:"url"`
	Headers map[string]string `json:"headers"`
}

// PrometheusConfig exposes metric observations in Prometheus text format.
type PrometheusConfig struct {
	Enabled bool   `json:"enabled"`
	Listen  string `json:"listen"`
	Path    string `json:"path"`
}

// OTLPConfig posts one OTLP/HTTP JSON signal to a collector endpoint.
type OTLPConfig struct {
	Enabled  bool              `json:"enabled"`
	Endpoint string            `json:"endpoint"`
	Headers  map[string]string `json:"headers"`
}
