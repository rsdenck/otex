package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	SpringBootURL      string
	SpringBootUser     string
	SpringBootPassword string
	SpringBootToken    string
	InsecureTLS        bool
	TimeoutSeconds     int
	ScrapeInterval     int
	MetricsListen      string
	ExporterListen     string
	ZabbixHost         string
	ZabbixPort         int
	OTELEnabled        bool
	OTELTracingURL     string
	OTELMetricsURL     string
}

func Load(path string) (*Config, error) {
	cfg := &Config{
		SpringBootURL:      getEnv("SPRING_BOOT_URL", "http://localhost:8080"),
		SpringBootUser:     getEnv("SPRING_BOOT_USER", ""),
		SpringBootPassword: getEnv("SPRING_BOOT_PASSWORD", ""),
		SpringBootToken:    getEnv("SPRING_BOOT_TOKEN", ""),
		InsecureTLS:        getEnvBool("SPRING_BOOT_INSECURE_TLS", false),
		TimeoutSeconds:     getEnvInt("SPRING_BOOT_TIMEOUT_SECONDS", 10),
		ScrapeInterval:     getEnvInt("SPRING_BOOT_SCRAPE_INTERVAL", 30),
		MetricsListen:      getEnv("OTEX_METRICS_LISTEN", ":9191"),
		ExporterListen:     getEnv("OTEX_EXPORTER_LISTEN", ":9192"),
		ZabbixHost:         getEnv("ZABBIX_HOST", "localhost"),
		ZabbixPort:         getEnvInt("ZABBIX_PORT", 10051),
		OTELEnabled:        getEnvBool("OTEL_ENABLED", false),
		OTELTracingURL:     getEnv("OTEL_TRACING_URL", ""),
		OTELMetricsURL:     getEnv("OTEL_METRICS_URL", ""),
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.SpringBootURL == "" {
		return fmt.Errorf("SPRING_BOOT_URL nao pode estar vazio")
	}
	if c.TimeoutSeconds <= 0 {
		return fmt.Errorf("SPRING_BOOT_TIMEOUT_SECONDS deve ser maior que zero")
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
