package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Config representa a configuracao do exporter otex-traefik.
type Config struct {
	TraefikURL      string
	TraefikAPIPath  string
	TraefikUser     string
	TraefikPassword string
	TraefikToken    string
	InsecureTLS     bool
	TimeoutSeconds  int
	ScrapeInterval  int
	MetricsListen   string
	ExporterListen  string
	ZabbixHost      string
	ZabbixPort      int
	OTELEnabled     bool
	OTELTracingURL  string
	OTELMetricsURL  string
}

// Load carrega a configuracao de variaveis de ambiente e arquivo (se fornecido).
func Load(path string) (*Config, error) {
	cfg := &Config{
		TraefikURL:      getEnv("TRAEFIK_URL", "http://localhost:8080"),
		TraefikAPIPath:  getEnv("TRAEFIK_API_PATH", "/api"),
		TraefikUser:     getEnv("TRAEFIK_USER", ""),
		TraefikPassword: getEnv("TRAEFIK_PASSWORD", ""),
		TraefikToken:    getEnv("TRAEFIK_TOKEN", ""),
		InsecureTLS:     getEnvBool("TRAEFIK_INSECURE_TLS", false),
		TimeoutSeconds:  getEnvInt("TRAEFIK_TIMEOUT_SECONDS", 10),
		ScrapeInterval:  getEnvInt("TRAEFIK_SCRAPE_INTERVAL", 30),
		MetricsListen:   getEnv("OTEX_METRICS_LISTEN", ":9190"),
		ExporterListen:  getEnv("OTEX_EXPORTER_LISTEN", ":9191"),
		ZabbixHost:      getEnv("ZABBIX_HOST", "localhost"),
		ZabbixPort:      getEnvInt("ZABBIX_PORT", 10051),
		OTELEnabled:     getEnvBool("OTEL_ENABLED", false),
		OTELTracingURL:  getEnv("OTEL_TRACING_URL", ""),
		OTELMetricsURL:  getEnv("OTEL_METRICS_URL", ""),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.TraefikURL == "" {
		return fmt.Errorf("TRAEFIK_URL nao pode estar vazio")
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("TRAEFIK_TIMEOUT_SECONDS deve ser maior que zero")
	}
	if c.ScrapeInterval <= 0 {
		return fmt.Errorf("TRAEFIK_SCRAPE_INTERVAL deve ser maior que zero")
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

func (c *Config) APIEndpoint() string {
	base := strings.TrimRight(c.TraefikURL, "/")
	path := strings.TrimLeft(c.TraefikAPIPath, "/")
	return base + "/" + path
}
