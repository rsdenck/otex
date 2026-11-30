package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	NginxURL         string
	NginxUser        string
	NginxPassword    string
	NginxToken       string
	InsecureTLS      bool
	TimeoutSeconds   int
	ScrapeInterval   int
	MetricsListen    string
	ExporterListen   string
	ZabbixHost       string
	ZabbixPort       int
	OTELEnabled      bool
	OTELTracingURL   string
	OTELMetricsURL   string
}

func Load(path string) (*Config, error) {
	cfg := &Config{
		NginxURL:         getEnv("NGINX_URL", "http://localhost:8080"),
		NginxUser:        getEnv("NGINX_USER", ""),
		NginxPassword:    getEnv("NGINX_PASSWORD", ""),
		NginxToken:       getEnv("NGINX_TOKEN", ""),
		InsecureTLS:      getEnvBool("NGINX_INSECURE_TLS", false),
		TimeoutSeconds:   getEnvInt("NGINX_TIMEOUT_SECONDS", 10),
		ScrapeInterval:   getEnvInt("NGINX_SCRAPE_INTERVAL", 30),
		MetricsListen:    getEnv("OTEX_METRICS_LISTEN", ":9192"),
		ExporterListen:   getEnv("OTEX_EXPORTER_LISTEN", ":9193"),
		ZabbixHost:       getEnv("ZABBIX_HOST", "localhost"),
		ZabbixPort:       getEnvInt("ZABBIX_PORT", 10051),
		OTELEnabled:      getEnvBool("OTEL_ENABLED", false),
		OTELTracingURL:   getEnv("OTEL_TRACING_URL", ""),
		OTELMetricsURL:   getEnv("OTEL_METRICS_URL", ""),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.NginxURL == "" {
		return fmt.Errorf("NGINX_URL nao pode estar vazio")
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("NGINX_TIMEOUT_SECONDS deve ser maior que zero")
	}
	return nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvBool(key string, def bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return def
	}
	return b
}

func getEnvInt(key string, def int) int {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return def
	}
	return n
}
