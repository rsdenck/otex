// Copyright (c) 2026 rsdenck
// Cliente da API do Podman via socket Unix
// Implementa acesso apenas leitura para observabilidade de containers

package podman

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"

	"otex-podman/internal/config"
)

// Client é o cliente da API do Podman via socket Unix
type Client struct {
	socketPath string
	httpClient *http.Client
	logger     *slog.Logger
}

// Container representa um container Podman (resposta da API)
type Container struct {
	ID         string    `json:"Id"`
	Names      []string  `json:"Names"`
	Image      string    `json:"Image"`
	ImageID    string    `json:"ImageID"`
	Command    string    `json:"Command"`
	Created    int64     `json:"Created"`
	State      string    `json:"State"`
	Status     string    `json:"Status"`
	RestartCount int     `json:"RestartCount"`
	Platform   string    `json:"Platform"`
	Mounts     []Mount   `json:"Mounts"`
	NetworkSettings NetworkSettings `json:"NetworkSettings"`
	Labels     map[string]string `json:"Labels"`
}

// Mount representa um mount point do container
type Mount struct {
	Type        string `json:"Type"`
	Name        string `json:"Name"`
	Source      string `json:"Source"`
	Destination string `json:"Destination"`
	Driver      string `json:"Driver"`
	Mode        string `json:"Mode"`
	RW          bool   `json:"RW"`
	Propagation string `json:"Propagation"`
}

// NetworkSettings representa as configurações de rede do container
type NetworkSettings struct {
	Networks map[string]Network `json:"Networks"`
}

// Network representa uma rede do container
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
	Blkio     Blkio     `json:"blkio_stats"`
	Pids      Pids      `json:"pids_stats"`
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
	CPUUsage        CPUUsage    `json:"cpu_usage"`
	SystemCPUUsage  uint64      `json:"system_cpu_usage"`
	OnlineCPUs      uint32      `json:"online_cpus"`
	ThrottlingData  ThrottlingData `json:"throttling_data"`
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

// NetworkStats representa estatísticas de rede por interface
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

// Blkio representa estatísticas de I/O de bloco
type Blkio struct {
	IoServiceBytesRecursive []BlkioEntry `json:"io_service_bytes_recursive"`
}

// BlkioEntry representa uma entrada de I/O de bloco
type BlkioEntry struct {
	Major uint64 `json:"major"`
	Minor uint64 `json:"minor"`
	Op    string `json:"op"`
	Value uint64 `json:"value"`
}

// Pids representa estatísticas de processos
type Pids struct {
	Current uint64 `json:"current"`
}

// Network representa uma rede do Podman
type PodmanNetwork struct {
	Name   string `json:"Name"`
	ID     string `json:"Id"`
	Driver string `json:"Driver"`
	Scope  string `json:"Scope"`
	EnableIPv6 bool `json:"EnableIPv6"`
	IPAM   IPAM   `json:"IPAM"`
}

// IPAM representa configuração de IPAM de uma rede
type IPAM struct {
	Driver  string `json:"Driver"`
	Config  []IPAMConfig `json:"Config"`
}

// IPAMConfig representa configuração de IPAM
type IPAMConfig struct {
	Subnet     string `json:"Subnet"`
	IPRange    string `json:"IPRange"`
	Gateway    string `json:"Gateway"`
	AuxAddress []string `json:"AuxAddress"`
}

// Volume representa um volume do Podman
type Volume struct {
	Name     string            `json:"Name"`
	Driver   string            `json:"Driver"`
	Mountpoint string          `json:"Mountpoint"`
	Labels   map[string]string `json:"Labels"`
	Scope    string            `json:"Scope"`
}

// Event representa um evento do Podman
type Event struct {
	Type     string                 `json:"Type"`
	Status   string                 `json:"Status"`
	ID       string                 `json:"ID"`
	From     string                 `json:"From"`
	Time     int64                  `json:"time"`
	TimeNano int64                  `json:"timeNano"`
	Actor    map[string]interface{} `json:"Actor"`
	Scope    string                 `json:"Scope"`
}

// New cria um novo cliente Podman
func New(socketPath string, logger *slog.Logger) (*Client, error) {
	if _, err := os.Stat(socketPath); os.IsNotExist(err) {
		return nil, fmt.Errorf("socket do Podman nao encontrado: %s", socketPath)
	}

	transport := &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}

	httpClient := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
	}

	return &Client{
		socketPath: socketPath,
		httpClient: httpClient,
		logger:     logger,
	}, nil
}

// ListContainers lista todos os containers do Podman
func (c *Client) ListContainers(ctx context.Context) ([]Container, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/containers/json?all=1", nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}

	var containers []Container
	if err := json.Unmarshal(body, &containers); err != nil {
		return nil, fmt.Errorf("fazer parse JSON: %w", err)
	}

	return containers, nil
}

// GetContainerStats obtém estatísticas de um container específico
func (c *Client) GetContainerStats(ctx context.Context, containerID string) (*ContainerStats, error) {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("http://localhost/containers/%s/stats?stream=false", containerID), nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}

	var stats ContainerStats
	if err := json.Unmarshal(body, &stats); err != nil {
		return nil, fmt.Errorf("fazer parse JSON: %w", err)
	}

	return &stats, nil
}

// ListNetworks lista todas as redes do Podman
func (c *Client) ListNetworks(ctx context.Context) ([]PodmanNetwork, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/networks/json", nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}

	var networks []PodmanNetwork
	if err := json.Unmarshal(body, &networks); err != nil {
		return nil, fmt.Errorf("fazer parse JSON: %w", err)
	}

	return networks, nil
}

// ListVolumes lista todos os volumes do Podman
func (c *Client) ListVolumes(ctx context.Context) ([]Volume, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/volumes/json", nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}

	var result struct {
		Volumes []Volume `json:"Volumes"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("fazer parse JSON: %w", err)
	}

	return result.Volumes, nil
}

// GetVersion obtém informações da versão do Podman
func (c *Client) GetVersion(ctx context.Context) (map[string]interface{}, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", "http://localhost/version", nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ler resposta: %w", err)
	}

	var version map[string]interface{}
	if err := json.Unmarshal(body, &version); err != nil {
		return nil, fmt.Errorf("fazer parse JSON: %w", err)
	}

	return version, nil
}

// WatchEvents observa eventos do Podman em tempo real
func (c *Client) WatchEvents(ctx context.Context, since int64, handler func(Event)) error {
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("http://localhost/events?since=%d", since), nil)
	if err != nil {
		return fmt.Errorf("criar requisicao: %w", err)
	}
	req.Host = c.socketPath

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executar requisicao: %w", err)
	}
	defer resp.Body.Close()

	decoder := json.NewDecoder(resp.Body)
	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			var event Event
			if err := decoder.Decode(&event); err != nil {
				if err == io.EOF {
					return nil
				}
				return fmt.Errorf("decodificar evento: %w", err)
			}
			handler(event)
		}
	}
}

// Health verifica se o socket do Podman está acessível
func (c *Client) Health(ctx context.Context) error {
	_, err := c.GetVersion(ctx)
	return err
}

// Config retorna a configuração do cliente (para compatibilidade com config.PodmanConfig)
func (c *Client) Config() config.PodmanConfig {
	return config.PodmanConfig{
		SocketPath:     c.socketPath,
		TimeoutSeconds: int(c.httpClient.Timeout.Seconds()),
	}
}

// SocketPath retorna o caminho do socket do Podman
func (c *Client) SocketPath() string {
	return c.socketPath
}

// HTTPClient retorna o cliente HTTP subjacente
func (c *Client) HTTPClient() *http.Client {
	return c.httpClient
}

// CleanName retorna o nome do container sem a barra inicial
func (c Container) CleanName() string {
	if len(c.Names) == 0 {
		return "unknown"
	}
	name := c.Names[0]
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	return name
}
