// Copyright (c) 2026 rsdenck
// Coletor de observabilidade de rede de containers Podman

package collector

import (
	"context"
	"log/slog"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// NetworkCollector coleta informações de rede e conexões de containers
type NetworkCollector struct {
	client *podman.Client
	logger *slog.Logger
}

// NewNetwork cria um novo coletor de rede
func NewNetwork(client *podman.Client, logger *slog.Logger) *NetworkCollector {
	return &NetworkCollector{
		client: client,
		logger: logger,
	}
}

// Collect coleta informações de rede dos containers
func (nc *NetworkCollector) Collect(ctx context.Context, hostID, hostName string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	if !nc.enabled() {
		return batch, nil
	}

	nc.logger.Info("coleta de rede via conntrack/eBPF nao implementada nesta versao",
		"note", "habilitar network.use_conntrack ou network.use_ebpf para coleta de conexoes reais")

	// Descobrir redes do Podman
	networks, err := nc.client.ListNetworks(ctx)
	if err != nil {
		nc.logger.Warn("falha ao listar redes", "error", err)
		return batch, nil
	}

	for _, net := range networks {
		batch.AddResource(contract.ResourceAttributes{
			HostID:         hostID,
			HostName:       hostName,
			HostType:       "linux",
			ContainerRuntime: "podman",
			ContainerNetworkName: net.Name,
			ServiceName:    "podman-network-" + net.Name,
			ServiceNamespace: "podman",
			ExtraAttributes: map[string]string{
				"network.id":   net.ID,
				"network.driver": net.Driver,
				"network.scope": net.Scope,
				"network.enable_ipv6": formatBool(net.EnableIPv6),
			},
		})

		// Adicionar informações de IPAM
		for _, cfg := range net.IPAM.Config {
			batch.AddResource(contract.ResourceAttributes{
				HostID:         hostID,
				HostName:       hostName,
				HostType:       "linux",
				ContainerRuntime: "podman",
				ContainerNetworkName: net.Name,
				ServiceName:    "podman-network-ipam-" + net.Name,
				ServiceNamespace: "podman",
				ExtraAttributes: map[string]string{
					"network.id":      net.ID,
					"network.driver":  net.Driver,
					"network.subnet":  cfg.Subnet,
					"network.gateway": cfg.Gateway,
					"network.ip_range": cfg.IPRange,
				},
			})
			break
		}
	}

	return batch, nil
}

// enabled verifica se a coleta de rede está habilitada
func (nc *NetworkCollector) enabled() bool {
	return false // desabilitado por padrão, requer conntrack/eBPF
}

// formatBool formata um booleano para string
func formatBool(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// ConnectionInfo representa uma conexão de rede observada
type ConnectionInfo struct {
	SourceIP      string
	DestIP        string
	SourcePort    uint16
	DestPort      uint16
	Protocol      string
	State         string
	BytesSent     uint64
	BytesReceived uint64
	ContainerID   string
	Timestamp     time.Time
}
