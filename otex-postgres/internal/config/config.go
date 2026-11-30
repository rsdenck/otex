package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	PostgresHost     string
	PostgresPort     int
	PostgresUser     string
	PostgresPassword string
	PostgresDB       string
	SSLMode          string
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
		PostgresHost:     getEnv("POSTGRES_HOST", "localhost"),
		PostgresPort:     getEnvInt("POSTGRES_PORT", 5432),
		PostgresUser:     getEnv("POSTGRES_USER", "postgres"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD", ""),
		PostgresDB:       getEnv("POSTGRES_DB", "postgres"),
		SSLMode:          getEnv("POSTGRES_SSL_MODE", "disable"),
		TimeoutSeconds:   getEnvInt("POSTGRES_TIMEOUT_SECONDS", 10),
		ScrapeInterval:   getEnvInt("POSTGRES_SCRAPE_INTERVAL", 30),
		MetricsListen:    getEnv("OTEX_METRICS_LISTEN", ":9193"),
		ExporterListen:   getEnv("OTEX_EXPORTER_LISTEN", ":9194"),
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
	if c.PostgresHost == "" {
		return fmt.Errorf("POSTGRES_HOST nao pode estar vazio")
	}
	if c.PostgresPort <= 0 {
		return fmt.Errorf("POSTGRES_PORT deve ser maior que zero")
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
