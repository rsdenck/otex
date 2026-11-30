// Copyright (c) 2026 rsdenck
// Gerenciamento de configuração declarativa YAML para otex-podman

package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Config representa a configuração completa do otex-podman
type Config struct {
	HostID         string             `yaml:"host_id" json:"host_id"`
	HostName       string             `yaml:"host_name" json:"host_name"`
	HostType       string             `yaml:"host_type" json:"host_type"`

	Podman PodmanConfig       `yaml:"podman" json:"podman"`

	Discovery DiscoveryConfig    `yaml:"discovery" json:"discovery"`

	Metrics   MetricsConfig      `yaml:"metrics" json:"metrics"`
	Logs      LogsConfig         `yaml:"logs" json:"logs"`
	Events    EventsConfig       `yaml:"events" json:"events"`
	Network   NetworkConfig      `yaml:"network" json:"network"`
	Resource  ResourceConfig     `yaml:"resource" json:"resource"`

	OTLP      OTLPConfig         `yaml:"otlp" json:"otlp"`

	Health    HealthConfig       `yaml:"health" json:"health"`
	Server    ServerConfig       `yaml:"server" json:"server"`

	Logging   LoggingConfig      `yaml:"logging" json:"logging"`
}

// PodmanConfig configuração de acesso ao Podman
type PodmanConfig struct {
	SocketPath    string `yaml:"socket_path" json:"socket_path"`
	TimeoutSeconds int    `yaml:"timeout_seconds" json:"timeout_seconds"`
}

// DiscoveryConfig configuração de descoberta dinâmica
type DiscoveryConfig struct {
	Enabled            bool   `yaml:"enabled" json:"enabled"`
	IntervalSeconds    int    `yaml:"interval_seconds" json:"interval_seconds"`
	DiscoverContainers bool   `yaml:"discover_containers" json:"discover_containers"`
	DiscoverPods       bool   `yaml:"discover_pods" json:"discover_pods"`
	DiscoverImages     bool   `yaml:"discover_images" json:"discover_images"`
	DiscoverVolumes    bool   `yaml:"discover_volumes" json:"discover_volumes"`
	DiscoverNetworks   bool   `yaml:"discover_networks" json:"discover_networks"`
	DiscoverEvents     bool   `yaml:"discover_events" json:"discover_events"`
}

// Filtros para seleção/exclusão de containers
type ContainerFilter struct {
	Names   []string `yaml:"names" json:"names"`
	Images  []string `yaml:"images" json:"images"`
	Labels  []string `yaml:"labels" json:"labels"`
	States  []string `yaml:"states" json:"states"`
	Exclude []string `yaml:"exclude" json:"exclude"`
}

// MetricsConfig configuração de coleta de métricas
type MetricsConfig struct {
	Enabled        bool             `yaml:"enabled" json:"enabled"`
	IntervalSeconds int            `yaml:"interval_seconds" json:"interval_seconds"`
	Containers     ContainerFilter  `yaml:"containers" json:"containers"`
}

// LogsConfig configuração de coleta de logs
type LogsConfig struct {
	Enabled        bool             `yaml:"enabled" json:"enabled"`
	IntervalSeconds int            `yaml:"interval_seconds" json:"interval_seconds"`
	Containers     ContainerFilter  `yaml:"containers" json:"containers"`
	MaxLineBytes   int              `yaml:"max_line_bytes" json:"max_line_bytes"`
	Multiline      bool             `yaml:"multiline" json:"multiline"`
	Since          string           `yaml:"since" json:"since"`
}

// EventsConfig configuração de coleta de eventos
type EventsConfig struct {
	Enabled        bool             `yaml:"enabled" json:"enabled"`
	IntervalSeconds int            `yaml:"interval_seconds" json:"interval_seconds"`
	Containers     ContainerFilter  `yaml:"containers" json:"containers"`
}

// NetworkConfig configuração de observabilidade de rede
type NetworkConfig struct {
	Enabled        bool             `yaml:"enabled" json:"enabled"`
	IntervalSeconds int            `yaml:"interval_seconds" json:"interval_seconds"`
	DiscoverConnections bool        `yaml:"discover_connections" json:"discover_connections"`
	UseConntrack   bool             `yaml:"use_conntrack" json:"use_conntrack"`
	UseEBPF        bool             `yaml:"use_ebpf" json:"use_ebpf"`
}

// ResourceConfig configuração de observabilidade de recursos
type ResourceConfig struct {
	Enabled        bool             `yaml:"enabled" json:"enabled"`
	IntervalSeconds int            `yaml:"interval_seconds" json:"interval_seconds"`
	Containers     ContainerFilter  `yaml:"containers" json:"containers"`
}

// OTLPConfig configuração de exportação OTLP/gRPC
type OTLPConfig struct {
	Enabled       bool   `yaml:"enabled" json:"enabled"`
	Endpoint      string `yaml:"endpoint" json:"endpoint"`
	Insecure      bool   `yaml:"insecure" json:"insecure"`
	TimeoutSeconds int   `yaml:"timeout_seconds" json:"timeout_seconds"`
	Compression   bool   `yaml:"compression" json:"compression"`
	MetricsIntervalSeconds int `yaml:"metrics_interval_seconds" json:"metrics_interval_seconds"`
}

// HealthConfig configuração de health checks
type HealthConfig struct {
	Enabled       bool   `yaml:"enabled" json:"enabled"`
	IntervalSeconds int   `yaml:"interval_seconds" json:"interval_seconds"`
	ListenAddress string `yaml:"listen_address" json:"listen_address"`
}

// ServerConfig configuração do servidor HTTP interno
type ServerConfig struct {
	Enabled       bool   `yaml:"enabled" json:"enabled"`
	ListenAddress string `yaml:"listen_address" json:"listen_address"`
}

// LoggingConfig configuração de logs internos do agente
type LoggingConfig struct {
	Level  string `yaml:"level" json:"level"`
	Format string `yaml:"format" json:"format"`
}

// Load carrega a configuração de um arquivo YAML
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("ler arquivo de configuracao %s: %w", path, err)
	}

	cfg := &Config{
		HostID:         "",
		HostName:       "",
		HostType:       "linux",
		Podman: PodmanConfig{
			SocketPath:     "/run/podman/podman.sock",
			TimeoutSeconds: 30,
		},
		Discovery: DiscoveryConfig{
			Enabled:            true,
			IntervalSeconds:    30,
			DiscoverContainers: true,
			DiscoverPods:       true,
			DiscoverImages:     true,
			DiscoverVolumes:    true,
			DiscoverNetworks:   true,
			DiscoverEvents:     true,
		},
		Metrics: MetricsConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			Containers:     ContainerFilter{},
		},
		Logs: LogsConfig{
			Enabled:        true,
			IntervalSeconds: 10,
			Containers:     ContainerFilter{},
			MaxLineBytes:   65536,
			Multiline:      true,
			Since:          "1m",
		},
		Events: EventsConfig{
			Enabled:        true,
			IntervalSeconds: 5,
			Containers:     ContainerFilter{},
		},
		Network: NetworkConfig{
			Enabled:                false,
			IntervalSeconds:        30,
			DiscoverConnections:   false,
			UseConntrack:          false,
			UseEBPF:               false,
		},
		Resource: ResourceConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			Containers:     ContainerFilter{},
		},
		OTLP: OTLPConfig{
			Enabled:               true,
			Endpoint:              "10.190.90.60:4317",
			Insecure:              true,
			TimeoutSeconds:        30,
			Compression:           true,
			MetricsIntervalSeconds: 30,
		},
		Health: HealthConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			ListenAddress:  ":9595",
		},
		Server: ServerConfig{
			Enabled:        true,
			ListenAddress:  ":9595",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}

	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("fazer parse YAML: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.HostID == "" {
		return fmt.Errorf("host_id nao pode estar vazio")
	}
	if c.Podman.SocketPath == "" {
		return fmt.Errorf("podman.socket_path nao pode estar vazio")
	}
	if c.OTLP.Enabled && c.OTLP.Endpoint == "" {
		return fmt.Errorf("otlp.endpoint nao pode estar vazio quando otlp.habilitado")
	}
	return nil
}

// DefaultConfig retorna uma configuração com valores padrão
func DefaultConfig(hostID, hostName string) *Config {
	return &Config{
		HostID:         hostID,
		HostName:       hostName,
		HostType:       "linux",
		Podman: PodmanConfig{
			SocketPath:     "/run/podman/podman.sock",
			TimeoutSeconds: 30,
		},
		Discovery: DiscoveryConfig{
			Enabled:            true,
			IntervalSeconds:    30,
			DiscoverContainers: true,
			DiscoverPods:       true,
			DiscoverImages:     true,
			DiscoverVolumes:    true,
			DiscoverNetworks:   true,
			DiscoverEvents:     true,
		},
		Metrics: MetricsConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			Containers:     ContainerFilter{},
		},
		Logs: LogsConfig{
			Enabled:        true,
			IntervalSeconds: 10,
			Containers:     ContainerFilter{},
			MaxLineBytes:   65536,
			Multiline:      true,
			Since:          "1m",
		},
		Events: EventsConfig{
			Enabled:        true,
			IntervalSeconds: 5,
			Containers:     ContainerFilter{},
		},
		Network: NetworkConfig{
			Enabled:                false,
			IntervalSeconds:        30,
			DiscoverConnections:   false,
			UseConntrack:          false,
			UseEBPF:               false,
		},
		Resource: ResourceConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			Containers:     ContainerFilter{},
		},
		OTLP: OTLPConfig{
			Enabled:               true,
			Endpoint:              "10.190.90.60:4317",
			Insecure:              true,
			TimeoutSeconds:        30,
			Compression:           true,
			MetricsIntervalSeconds: 30,
		},
		Health: HealthConfig{
			Enabled:        true,
			IntervalSeconds: 30,
			ListenAddress:  ":9595",
		},
		Server: ServerConfig{
			Enabled:        true,
			ListenAddress:  ":9595",
		},
		Logging: LoggingConfig{
			Level:  "info",
			Format: "json",
		},
	}
}
