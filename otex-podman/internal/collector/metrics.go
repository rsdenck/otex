// Copyright (c) 2026 rsdenck
// Coletor de métricas de containers Podman
// Implementa coleta de CPU, memória, rede, I/O, processos e outros recursos

package collector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// MetricsCollector coleta métricas de containers Podman
type MetricsCollector struct {
	client *podman.Client
	logger *slog.Logger
}

// ContainerMetrics representa as métricas de um container
type ContainerMetrics struct {
	ContainerID   string
	ContainerName string
	CPUPercent    float64
	CPUTotalUsage uint64
	CPUTrottled   uint64
	MemUsage      uint64
	MemLimit      uint64
	MemUtilization float64
	MemFailcnt    uint64
	NetRXBytes    uint64
	NetTXBytes    uint64
	NetRXPackets  uint64
	NetTXPackets  uint64
	NetRXErrors   uint64
	NetTXErrors   uint64
	NetRXDropped  uint64
	NetTXDropped  uint64
	IOReadBytes   uint64
	IOWriteBytes  uint64
	ProcessCount  uint64
	RestartCount  int
	UptimeSeconds float64
	ExitCode      int
	OOMCount      uint64
	HealthStatus  string
	Timestamp     time.Time
}

// New cria um novo coletor de métricas
func NewMetrics(client *podman.Client, logger *slog.Logger) *MetricsCollector {
	return &MetricsCollector{
		client: client,
		logger: logger,
	}
}

// Collect coleta métricas de todos os containers
func (m *MetricsCollector) Collect(ctx context.Context, containerID, containerName string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	stats, err := m.client.GetContainerStats(ctx, containerID)
	if err != nil {
		return nil, fmt.Errorf("obter stats do container %s: %w", containerID, err)
	}

	cm := m.buildMetrics(containerID, containerName, stats)

	// Adicionar recurso
	batch.AddResource(cm.Resource())

	// Adicionar métricas
	for _, metric := range cm.Metrics() {
		batch.AddMetric(metric)
	}

	return batch, nil
}

// buildMetrics constrói a estrutura de métricas a partir dos stats do Podman
func (m *MetricsCollector) buildMetrics(containerID, containerName string, stats *podman.ContainerStats) ContainerMetrics {
	ts := time.Now().UTC()

	cm := ContainerMetrics{
		ContainerID:   containerID,
		ContainerName: containerName,
		Timestamp:     ts,
	}

	// CPU
	if stats.Precpu.CPUUsage.TotalUsage > 0 && stats.CPU.OnlineCPUs > 0 {
		cpuDelta := float64(stats.CPU.CPUUsage.TotalUsage - stats.Precpu.CPUUsage.TotalUsage)
		systemDelta := float64(stats.CPU.SystemCPUUsage - stats.Precpu.CPUUsage.TotalUsage) // aproximação
		if systemDelta > 0 {
			cm.CPUPercent = (cpuDelta / systemDelta) * float64(stats.CPU.OnlineCPUs) * 100.0
		}
	}
	cm.CPUTotalUsage = stats.CPU.CPUUsage.TotalUsage
	if stats.CPU.ThrottlingData.ThrottledPeriods > 0 {
		cm.CPUTrottled = stats.CPU.ThrottlingData.ThrottledPeriods
	}

	// Memória
	cm.MemUsage = stats.Memory.Usage
	cm.MemLimit = stats.Memory.Limit
	if cm.MemLimit > 0 {
		cm.MemUtilization = (float64(cm.MemUsage) / float64(cm.MemLimit)) * 100.0
	}
	cm.MemFailcnt = stats.Memory.Failcnt

	// Rede
	for _, iface := range stats.Network {
		cm.NetRXBytes += iface.RxBytes
		cm.NetTXBytes += iface.TxBytes
		cm.NetRXPackets += iface.RxPackets
		cm.NetTXPackets += iface.TxPackets
		cm.NetRXErrors += iface.RxErrors
		cm.NetTXErrors += iface.TxErrors
		cm.NetRXDropped += iface.RxDropped
		cm.NetTXDropped += iface.TxDropped
	}

	// I/O de bloco
	for _, entry := range stats.Blkio.IoServiceBytesRecursive {
		if entry.Op == "Read" {
			cm.IOReadBytes += entry.Value
		} else if entry.Op == "Write" {
			cm.IOWriteBytes += entry.Value
		}
	}

	// Processos
	cm.ProcessCount = stats.Pids.Current

	// Reinicializações e uptime seriam obtidos da inspeção do container, não dos stats
	// Aqui usamos valores placeholder que seriam preenchidos pelo discovery
	cm.RestartCount = 0
	cm.UptimeSeconds = 0
	cm.ExitCode = 0
	cm.OOMCount = 0
	cm.HealthStatus = "unknown"

	return cm
}

// Resource retorna os atributos de recurso do container
func (cm *ContainerMetrics) Resource() contract.ResourceAttributes {
	return contract.ResourceAttributes{
		ContainerID:   cm.ContainerID[:12],
		ContainerName: cm.ContainerName,
		ContainerState: "running",
		ContainerRuntime: "podman",
		ServiceName:    cm.ContainerName,
		ServiceInstanceID: cm.ContainerID[:12],
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"container.restart_count": fmt.Sprintf("%d", cm.RestartCount),
			"container.health_status": cm.HealthStatus,
		},
	}
}

// Metrics retorna as métricas do container como métricas OpenTelemetry
func (cm *ContainerMetrics) Metrics() []contract.Metric {
	ts := cm.Timestamp
	res := cm.Resource()

	var metrics []contract.Metric

	// CPU percent
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.cpu.usage"],
		Value:      cm.CPUPercent,
		Type:       "gauge",
		Unit:       contract.UnitNames["percent"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "resource_usage"},
	})

	// CPU throttled
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.cpu.throttled"],
		Value:      float64(cm.CPUTrottled),
		Type:       "counter",
		Unit:       contract.UnitNames["count"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "resource_usage"},
	})

	// Memory usage
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.memory.usage"],
		Value:      float64(cm.MemUsage),
		Type:       "gauge",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "resource_usage"},
	})

	// Memory limit
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.memory.limit"],
		Value:      float64(cm.MemLimit),
		Type:       "gauge",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "resource_usage"},
	})

	// Memory utilization percent
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.memory.utilization"],
		Value:      cm.MemUtilization,
		Type:       "gauge",
		Unit:       contract.UnitNames["percent"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "resource_usage"},
	})

	// Network RX bytes
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.network.rx.bytes"],
		Value:      float64(cm.NetRXBytes),
		Type:       "counter",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "network", "direction": "rx"},
	})

	// Network TX bytes
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.network.tx.bytes"],
		Value:      float64(cm.NetTXBytes),
		Type:       "counter",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "network", "direction": "tx"},
	})

	// I/O read bytes
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.io.read.bytes"],
		Value:      float64(cm.IOReadBytes),
		Type:       "counter",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "io", "operation": "read"},
	})

	// I/O write bytes
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.io.write.bytes"],
		Value:      float64(cm.IOWriteBytes),
		Type:       "counter",
		Unit:       contract.UnitNames["bytes"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "io", "operation": "write"},
	})

	// Process count
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.process.count"],
		Value:      float64(cm.ProcessCount),
		Type:       "gauge",
		Unit:       contract.UnitNames["count"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "process"},
	})

	// Restart count
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.restart.count"],
		Value:      float64(cm.RestartCount),
		Type:       "counter",
		Unit:       contract.UnitNames["count"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "lifecycle"},
	})

	// Uptime
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.uptime"],
		Value:      cm.UptimeSeconds,
		Type:       "gauge",
		Unit:       contract.UnitNames["seconds"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "lifecycle"},
	})

	// Health status (1=healthy, 0=unhealthy/unknown)
	healthValue := 0.0
	if cm.HealthStatus == "healthy" {
		healthValue = 1.0
	}
	metrics = append(metrics, contract.Metric{
		Resource:   res,
		Name:       contract.MetricNames["container.health.status"],
		Value:      healthValue,
		Type:       "gauge",
		Unit:       contract.UnitNames["boolean"],
		Labels:     map[string]string{"container_id": cm.ContainerID, "container_name": cm.ContainerName},
		Timestamp:  ts,
		Attributes: map[string]string{"metric_type": "health"},
	})

	return metrics
}

// IsHealthy verifica se o container está saudável baseado nas métricas
func (cm *ContainerMetrics) IsHealthy() bool {
	return cm.HealthStatus == "healthy" || cm.HealthStatus == ""
}
