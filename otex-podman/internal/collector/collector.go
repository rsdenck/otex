// Copyright (c) 2026 rsdenck
// Coletor de métricas do Podman via socket Unix
// Implementa instrumentação real de containers Podman para o Zabbix 8 APM

package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"otex-podman/internal/contract"
)

// Collector é responsável por coletar métricas do Podman via socket Unix
type Collector struct {
	socketPath string
	client     *http.Client
	baseURL    string
}

// ContainerInfo representa informações de um container Podman
type ContainerInfo struct {
	ID         string    `json:"Id"`
	Names      []string  `json:"Names"`
	Image      string    `json:"Image"`
	ImageID    string    `json:"ImageID"`
	Command    string    `json:"Command"`
	Created    int64     `json:"Created"`
	State      string    `json:"State"`
	Status     string    `json:"Status"`
	RestartCount int     `json:"RestartCount"`
	Networks   []Network `json:"NetworkSettings.Networks"`
}

// Network representa configuração de rede de um container
type Network struct {
	NetworkID   string `json:"NetworkID"`
	EndpointID  string `json:"EndpointID"`
	Gateway     string `json:"Gateway"`
	IPAddress   string `json:"IPAddress"`
	IPPrefixLen int    `json:"IPPrefixLen"`
	MacAddress  string `json:"MacAddress"`
}

// ContainerStats representa estatísticas de um container
type ContainerStats struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Read      time.Time `json:"read"`
	Precpu    Precpu    `json:"precpu_stats"`
	CPU       CPU       `json:"cpu_stats"`
	Memory    Memory    `json:"memory_stats"`
	Network   NetworkStats `json:"networks"`
}

// Precpu representa estatísticas de CPU anteriores
type Precpu struct {
	CPUUsage CPUUsage `json:"cpu_usage"`
}

// CPUUsage representa uso de CPU
type CPUUsage struct {
	TotalUsage        uint64 `json:"total_usage"`
	PercpuUsage       []uint64 `json:"percpu_usage"`
	UsageInUsermode   uint64 `json:"usage_in_usermode"`
	UsageInKernelmode uint64 `json:"usage_in_kernelmode"`
}

// CPU representa estatísticas atuais de CPU
type CPU struct {
	CPUUsage CPUUsage `json:"cpu_usage"`
	SystemCPUUsage uint64 `json:"system_cpu_usage"`
	OnlineCPUs uint32 `json:"online_cpus"`
	ThrottlingData ThrottlingData `json:"throttling_data"`
}

// ThrottlingData representa dados de throttling de CPU
type ThrottlingData struct {
	Periods          uint64 `json:"periods"`
	ThrottledPeriods uint64 `json:"throttled_periods"`
	ThrottledTime    uint64 `json:"throttled_time"`
}

// Memory representa estatísticas de memória
type Memory struct {
	Usage            uint64            `json:"usage"`
	Limit            uint64            `json:"limit"`
	Max              uint64            `json:"max"`
	Failcnt          uint64            `json:"failcnt"`
	Stats            map[string]uint64 `json:"stats"`
}

// NetworkStats representa estatísticas de rede
type NetworkStats map[string]NetworkInterface

// NetworkInterface representa estatísticas de uma interface de rede
type NetworkInterface struct {
	Name        string `json:"name"`
	RxBytes     uint64 `json:"rx_bytes"`
	RxPackets   uint64 `json:"rx_packets"`
	RxErrors    uint64 `json:"rx_errors"`
	RxDropped   uint64 `json:"rx_dropped"`
	TxBytes     uint64 `json:"tx_bytes"`
	TxPackets   uint64 `json:"tx_packets"`
	TxErrors    uint64 `json:"tx_errors"`
	TxDropped   uint64 `json:"tx_dropped"`
}

// MetricCollection representa uma coleção de métricas coletadas
type MetricCollection struct {
	Timestamp   time.Time         `json:"timestamp"`
	Hostname    string            `json:"hostname"`
	Containers  []ContainerInfo   `json:"containers"`
	Stats       []ContainerStats  `json:"stats"`
	Metrics     []Metric          `json:"metrics"`
}

// Metric representa uma única métrica
type Metric struct {
	ContainerID string    `json:"container_id"`
	ContainerName string   `json:"container_name"`
	Name        string    `json:"name"`
	Value       float64   `json:"value"`
	Type        string    `json:"type"` // gauge, counter
	Unit        string    `json:"unit"`
	Timestamp   time.Time `json:"timestamp"`
}

// New cria um novo coletor do Podman
func New(ctx context.Context, socketPath string) (*Collector, error) {
	// Validar socket
	if _, err := os.Stat(socketPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("socket do Podman não encontrado: %s", socketPath)
	}

	// Configurar transporte HTTP via socket Unix
	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	hostname, _ := os.Hostname()

	c := &Collector{
		socketPath: socketPath,
		client:     client,
		baseURL:    "http://localhost",
	}

	log.Printf("Coletor do Podman inicializado (socket: %s, host: %s)", socketPath, hostname)

	return c, nil
}

// Collect coleta todas as métricas dos containers Podman
func (c *Collector) Collect(ctx context.Context) (*MetricCollection, error) {
	hostname, _ := os.Hostname()
	timestamp := time.Now().UTC()

	// Listar containers
	containers, err := c.listContainers(ctx)
	if err != nil {
		return nil, fmt.Errorf("erro ao listar containers: %w", err)
	}

	// Coletar estatísticas de cada container
	var stats []ContainerStats
	var metrics []Metric

	for _, container := range containers {
		stat, err := c.getContainerStats(ctx, container.ID)
		if err != nil {
			log.Printf("Aviso: erro ao obter stats do container %s: %v", container.ID, err)
			continue
		}
		stats = append(stats, *stat)

		// Gerar métricas a partir dos stats
		containerMetrics := c.buildMetrics(container, *stat, timestamp)
		metrics = append(metrics, containerMetrics...)
	}

	return &MetricCollection{
		Timestamp:   timestamp,
		Hostname:    hostname,
		Containers:  containers,
		Stats:       stats,
		Metrics:     metrics,
	}, nil
}

// listContainers lista todos os containers do Podman
func (c *Collector) listContainers(ctx context.Context) ([]ContainerInfo, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/containers/json?all=1", nil)
	if err != nil {
		return nil, err
	}
	req.Host = c.socketPath

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var containers []ContainerInfo
	if err := json.Unmarshal(body, &containers); err != nil {
		return nil, err
	}

	return containers, nil
}

// getContainerStats obtém estatísticas de um container específico
func (c *Collector) getContainerStats(ctx context.Context, containerID string) (*ContainerStats, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("%s/containers/%s/stats?stream=false", c.baseURL, containerID), nil)
	if err != nil {
		return nil, err
	}
	req.Host = c.socketPath

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	var stat ContainerStats
	if err := json.Unmarshal(body, &stat); err != nil {
		return nil, err
	}

	return &stat, nil
}

// buildMetrics constrói métricas a partir das informações do container e stats
func (c *Collector) buildMetrics(container ContainerInfo, stat ContainerStats, timestamp time.Time) []Metric {
	metrics := []Metric{}

	containerName := ""
	if len(container.Names) > 0 {
		containerName = container.Names[0]
		if len(containerName) > 0 && containerName[0] == '/' {
			containerName = containerName[1:]
		}
	}

	// Métrica: estado do container (1=running, 0=parado/outro)
	stateValue := 0.0
	if container.State == "running" {
		stateValue = 1.0
	}
	metrics = append(metrics, Metric{
		ContainerID:    container.ID,
		ContainerName:  containerName,
		Name:           "container.state",
		Value:          stateValue,
		Type:           "gauge",
		Unit:           "bool",
		Timestamp:      timestamp,
	})

	// Métrica: uso de CPU (percentual)
	cpuPercent := c.calculateCPUPercent(&stat)
	metrics = append(metrics, Metric{
		ContainerID:    container.ID,
		ContainerName:  containerName,
		Name:           "container.cpu.percent",
		Value:          cpuPercent,
		Type:           "gauge",
		Unit:           "%",
		Timestamp:      timestamp,
	})

	// Métrica: uso de memória (bytes)
	memUsage := float64(stat.Memory.Usage)
	metrics = append(metrics, Metric{
		ContainerID:    container.ID,
		ContainerName:  containerName,
		Name:           "container.memory.usage",
		Value:          memUsage,
		Type:           "gauge",
		Unit:           "bytes",
		Timestamp:      timestamp,
	})

	// Métrica: limite de memória (bytes)
	memLimit := float64(stat.Memory.Limit)
	if memLimit > 0 {
		metrics = append(metrics, Metric{
			ContainerID:    container.ID,
			ContainerName:  containerName,
			Name:           "container.memory.limit",
			Value:          memLimit,
			Type:           "gauge",
			Unit:           "bytes",
			Timestamp:      timestamp,
		})
	}

	// Métrica: uso de memória (percentual)
	if memLimit > 0 {
		memPercent := (memUsage / memLimit) * 100.0
		metrics = append(metrics, Metric{
			ContainerID:    container.ID,
			ContainerName:  containerName,
			Name:           "container.memory.percent",
			Value:          memPercent,
			Type:           "gauge",
			Unit:           "%",
			Timestamp:      timestamp,
		})
	}

	// Métrica: reinicializações
	metrics = append(metrics, Metric{
		ContainerID:    container.ID,
		ContainerName:  containerName,
		Name:           "container.restart.count",
		Value:          float64(container.RestartCount),
		Type:           "counter",
		Unit:           "count",
		Timestamp:      timestamp,
	})

	// Métrica: uptime (segundos)
	uptime := c.calculateUptime(container, timestamp)
	metrics = append(metrics, Metric{
		ContainerID:    container.ID,
		ContainerName:  containerName,
		Name:           "container.uptime",
		Value:          uptime,
		Type:           "gauge",
		Unit:           "s",
		Timestamp:      timestamp,
	})

	// Métricas de rede
	for _, netIf := range stat.Network {
		metrics = append(metrics, Metric{
			ContainerID:    container.ID,
			ContainerName:  containerName,
			Name:           "container.network.rx.bytes",
			Value:          float64(netIf.RxBytes),
			Type:           "counter",
			Unit:           "bytes",
			Timestamp:      timestamp,
		})
		metrics = append(metrics, Metric{
			ContainerID:    container.ID,
			ContainerName:  containerName,
			Name:           "container.network.tx.bytes",
			Value:          float64(netIf.TxBytes),
			Type:           "counter",
			Unit:           "bytes",
			Timestamp:      timestamp,
		})
	}

	return metrics
}

// calculateCPUPercent calcula o percentual de uso de CPU
func (c *Collector) calculateCPUPercent(stat *ContainerStats) float64 {
	previousCPU := stat.Precpu.CPUUsage.TotalUsage
	previousSystem := stat.Precpu.CPUUsage.TotalUsage // aproximação
	
	currentCPU := stat.CPU.CPUUsage.TotalUsage
	currentSystem := stat.CPU.SystemCPUUsage

	cpuDelta := float64(currentCPU - previousCPU)
	systemDelta := float64(currentSystem - previousSystem)

	if systemDelta > 0 && cpuDelta > 0 {
		return (cpuDelta / systemDelta) * float64(stat.CPU.OnlineCPUs) * 100.0
	}

	return 0.0
}

// calculateUptime calcula o uptime do container em segundos
func (c *Collector) calculateUptime(container ContainerInfo, timestamp time.Time) float64 {
	if container.State != "running" {
		return 0.0
	}

	createdTime := time.Unix(container.Created, 0)
	return timestamp.Sub(createdTime).Seconds()
}

// Health verifica se o socket do Podman está acessível
func (c *Collector) Health(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, "GET", c.baseURL+"/version", nil)
	if err != nil {
		return err
	}
	req.Host = c.socketPath

	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("erro HTTP %d", resp.StatusCode)
	}

	return nil
}
