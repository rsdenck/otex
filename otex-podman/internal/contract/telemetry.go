// Copyright (c) 2026 rsdenck
// Contrato de telemetria entre OTEX e ZT (Zabbix Templates)
// Define os nomes de métricas, tipos, unidades e discovery keys

package contract

const (
	// Nome do agente OTEX
	AgentName = "otex-podman"

	// Versão do contrato de telemetria
	ContractVersion = "v1.0.0"

	// Nomes de métricas coletadas
	MetricContainerState     = "container.state"
	MetricContainerCPUPct    = "container.cpu.percent"
	MetricContainerMemUsage  = "container.memory.usage"
	MetricContainerMemLimit  = "container.memory.limit"
	MetricContainerMemPct    = "container.memory.percent"
	MetricContainerRestart   = "container.restart.count"
	MetricContainerUptime    = "container.uptime"
	MetricContainerNetRx     = "container.network.rx.bytes"
	MetricContainerNetTx     = "container.network.tx.bytes"

	// Unidades
	UnitBool     = "bool"
	UnitPercent  = "%"
	UnitBytes    = "bytes"
	UnitCount    = "count"
	UnitSeconds  = "s"

	// Tipos de métrica
	TypeGauge   = "gauge"
	TypeCounter = "counter"

	// Chaves de discovery LLD (formato Zabbix)
	LLDContainerID     = "{#CONTAINER.ID}"
	LLDContainerName   = "{#CONTAINER.NAME}"
	LLDContainerImage  = "{#CONTAINER.IMAGE}"
	LLDContainerState  = "{#CONTAINER.STATE}"

	// Endpoints HTTP
	EndpointMetrics    = "/metrics"
	EndpointHealth     = "/health"
	EndpointDiscovery  = "/discovery/containers"

	// Tabelas ClickHouse para o Zabbix 8 APM
	CHTableMetrics    = "zabbix.otel_metrics_sum"
	CHTableLogs       = "zabbix.otel_logs"
	CHTableTraces     = "zabbix.otel_traces"

	// Portas
	DefaultListenPort = 9595
	DefaultPodmanSocket = "/run/podman/podman.sock"
)

// MetricDefinition define a definição de uma métrica para o template ZT
type MetricDefinition struct {
	Name        string
	Key         string
	Type        string
	Unit        string
	Description string
	Delay       int // segundos
}

// AvailableMetrics retorna todas as métricas disponíveis do otex-podman
func AvailableMetrics() []MetricDefinition {
	return []MetricDefinition{
		{
			Name:        "Container State",
			Key:         "container.state",
			Type:        TypeGauge,
			Unit:        UnitBool,
			Description: "Estado do container (1=executando, 0=parado)",
			Delay:       30,
		},
		{
			Name:        "CPU Percent",
			Key:         "container.cpu.percent",
			Type:        TypeGauge,
			Unit:        UnitPercent,
			Description: "Percentual de uso de CPU do container",
			Delay:       30,
		},
		{
			Name:        "Memory Usage",
			Key:         "container.memory.usage",
			Type:        TypeGauge,
			Unit:        UnitBytes,
			Description: "Uso de memória do container em bytes",
			Delay:       30,
		},
		{
			Name:        "Memory Limit",
			Key:         "container.memory.limit",
			Type:        TypeGauge,
			Unit:        UnitBytes,
			Description: "Limite de memória do container em bytes",
			Delay:       30,
		},
		{
			Name:        "Memory Percent",
			Key:         "container.memory.percent",
			Type:        TypeGauge,
			Unit:        UnitPercent,
			Description: "Percentual de uso de memória do container",
			Delay:       30,
		},
		{
			Name:        "Restart Count",
			Key:         "container.restart.count",
			Type:        TypeCounter,
			Unit:        UnitCount,
			Description: "Número de reinicializações do container",
			Delay:       60,
		},
		{
			Name:        "Uptime",
			Key:         "container.uptime",
			Type:        TypeGauge,
			Unit:        UnitSeconds,
			Description: "Tempo de atividade do container em segundos",
			Delay:       60,
		},
		{
			Name:        "Network RX Bytes",
			Key:         "container.network.rx.bytes",
			Type:        TypeCounter,
			Unit:        UnitBytes,
			Description: "Bytes recebidos pela rede do container",
			Delay:       30,
		},
		{
			Name:        "Network TX Bytes",
			Key:         "container.network.tx.bytes",
			Type:        TypeCounter,
			Unit:        UnitBytes,
			Description: "Bytes transmitidos pela rede do container",
			Delay:       30,
		},
	}
}
