// Copyright (c) 2026 rsdenck
// Discovery Engine - descoberta dinâmica de containers, pods, imagens, volumes e redes do Podman

package discovery

import (
	"context"
	"fmt"
	"log/slog"

	"otex-podman/internal/config"
	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// Discovery é o engine de descoberta dinâmica do Podman
type Discovery struct {
	client *podman.Client
	logger *slog.Logger
	cfg    *config.DiscoveryConfig
}

// ContainerDiscovery representa um container descoberto para LLD
type ContainerDiscovery struct {
	ContainerID    string            `json:"container.id"`
	ContainerName  string            `json:"container.name"`
	ContainerImage string            `json:"container.image.name"`
	ContainerImageTag string           `json:"container.image.tag"`
	ContainerState string            `json:"container.state"`
	ContainerStatus string            `json:"container.status"`
	ContainerCreated int64             `json:"container.created"`
	ContainerRuntime string            `json:"container.runtime"`
	HostID         string            `json:"host.id"`
	HostName       string            `json:"host.name"`
	Networks       []string          `json:"container.network.names"`
	Ports          []string          `json:"container.ports"`
	Labels         map[string]string `json:"container.labels"`
}

// New cria um novo engine de descoberta
func New(client *podman.Client, logger *slog.Logger, cfg *config.DiscoveryConfig, hostID, hostName string) *Discovery {
	return &Discovery{
		client: client,
		logger: logger,
		cfg:    cfg,
	}
}

// Discover executa a descoberta completa de recursos do Podman
func (d *Discovery) Discover(ctx context.Context, hostID, hostName string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	if !d.cfg.Enabled {
		return batch, nil
	}

	// Descobrir containers
	if d.cfg.DiscoverContainers {
		containers, err := d.client.ListContainers(ctx)
		if err != nil {
			d.logger.Warn("falha ao descobrir containers", "error", err)
		} else {
			for _, container := range containers {
				d.addContainerResource(batch, hostID, hostName, container)
			}
		}
	}

	// Descobrir redes
	if d.cfg.DiscoverNetworks {
		networks, err := d.client.ListNetworks(ctx)
		if err != nil {
			d.logger.Warn("falha ao descobrir redes", "error", err)
		} else {
			for _, network := range networks {
				d.addNetworkResource(batch, hostID, hostName, network)
			}
		}
	}

	// Descobrir volumes
	if d.cfg.DiscoverVolumes {
		volumes, err := d.client.ListVolumes(ctx)
		if err != nil {
			d.logger.Warn("falha ao descobrir volumes", "error", err)
		} else {
			for _, volume := range volumes {
				d.addVolumeResource(batch, hostID, hostName, volume)
			}
		}
	}

	d.logger.Info("descoberta concluida", "resources", len(batch.Resources))
	return batch, nil
}

// addContainerResource adiciona um recurso de container ao lote
func (d *Discovery) addContainerResource(batch *contract.TelemetryBatch, hostID, hostName string, container podman.Container) {
	// Extrair tag da imagem
	imageTag := container.Image
	imageName := container.Image
	if lastColon := lastIndexOf(container.Image, ":"); lastColon > 0 {
		imageName = container.Image[:lastColon]
		imageTag = container.Image[lastColon+1:]
	}

	res := contract.ResourceAttributes{
		HostID:         hostID,
		HostName:       hostName,
		HostType:       "linux",
		ContainerRuntime: "podman",
		ContainerID:    container.ID[:12],
		ContainerName:  d.cleanContainerName(container.Names),
		ContainerImage: imageName,
		ContainerImageTag: imageTag,
		ContainerState: container.State,
		ContainerStatus: container.Status,
		ContainerCreated: fmt.Sprintf("%d", container.Created),
		ServiceName:    d.cleanContainerName(container.Names),
		ServiceInstanceID: container.ID[:12],
		ServiceNamespace: "podman",
		ProcessCommand: container.Command,
		ExtraAttributes: map[string]string{
			"container.platform":      container.Platform,
			"container.restart_count": fmt.Sprintf("%d", container.RestartCount),
		},
	}
	for k, v := range container.Labels {
		res.ExtraAttributes["container.label."+k] = v
	}

	// Adicionar informações de rede
	if len(container.NetworkSettings.Networks) > 0 {
		var netNames []string
		for name := range container.NetworkSettings.Networks {
			netNames = append(netNames, name)
		}
		res.ContainerNetworkName = joinStrings(netNames, ",")
	}

	batch.AddResource(res)

	// Criar discovery entry para LLD do Zabbix
	lldEntry := contract.ResourceAttributes{
		HostID:         hostID,
		ContainerID:    container.ID[:12],
		ContainerName:  d.cleanContainerName(container.Names),
		ContainerImage: imageName,
		ContainerState: container.State,
		ServiceName:    d.cleanContainerName(container.Names),
		ExtraAttributes: map[string]string{
			"{#CONTAINER.ID}":      container.ID[:12],
			"{#CONTAINER.NAME}":    d.cleanContainerName(container.Names),
			"{#CONTAINER.IMAGE}":   imageName,
			"{#CONTAINER.STATE}":   container.State,
		},
	}
	batch.AddResource(lldEntry)
}

// addNetworkResource adiciona um recurso de rede ao lote
func (d *Discovery) addNetworkResource(batch *contract.TelemetryBatch, hostID, hostName string, network podman.PodmanNetwork) {
	res := contract.ResourceAttributes{
		HostID:         hostID,
		HostName:       hostName,
		HostType:       "linux",
		ContainerRuntime: "podman",
		ContainerNetworkName: network.Name,
		ServiceName:    "podman-network-" + network.Name,
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"network.id":   network.ID,
			"network.driver": network.Driver,
			"network.scope": network.Scope,
			"network.enable_ipv6": fmt.Sprintf("%v", network.EnableIPv6),
		},
	}

	// Adicionar informações de IPAM
	for _, cfg := range network.IPAM.Config {
		res.ExtraAttributes["network.subnet"] = cfg.Subnet
		res.ExtraAttributes["network.gateway"] = cfg.Gateway
		res.ExtraAttributes["network.ip_range"] = cfg.IPRange
		break // pegar apenas o primeiro
	}

	batch.AddResource(res)
}

// addVolumeResource adiciona um recurso de volume ao lote
func (d *Discovery) addVolumeResource(batch *contract.TelemetryBatch, hostID, hostName string, volume podman.Volume) {
	res := contract.ResourceAttributes{
		HostID:         hostID,
		HostName:       hostName,
		HostType:       "linux",
		ContainerRuntime: "podman",
		ServiceName:    "podman-volume-" + volume.Name,
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"volume.name":    volume.Name,
			"volume.driver":  volume.Driver,
			"volume.mountpoint": volume.Mountpoint,
			"volume.scope":   volume.Scope,
		},
	}
	for k, v := range volume.Labels {
		res.ExtraAttributes["volume.label."+k] = v
	}
	batch.AddResource(res)
}

// cleanContainerName remove a barra inicial do nome do container
func (d *Discovery) cleanContainerName(names []string) string {
	if len(names) == 0 {
		return "unknown"
	}
	name := names[0]
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	return name
}

// joinStrings junta strings com um separador
func joinStrings(strs []string, sep string) string {
	result := ""
	for i, s := range strs {
		if i > 0 {
			result += sep
		}
		result += s
	}
	return result
}

// lastIndexOf encontra o último índice de um separador em uma string
func lastIndexOf(s, sep string) int {
	for i := len(s) - 1; i >= 0; i-- {
		if string(s[i]) == sep {
			return i
		}
	}
	return -1
}

// LLDEntries retorna entradas de descoberta para o Zabbix LLD
func (d *Discovery) LLDEntries(batch *contract.TelemetryBatch) []map[string]string {
	var entries []map[string]string
	for _, res := range batch.Resources {
		if res.ContainerID != "" {
			entry := map[string]string{
				"{#CONTAINER.ID}":   res.ContainerID,
				"{#CONTAINER.NAME}": res.ContainerName,
				"{#CONTAINER.IMAGE}": res.ContainerImage,
				"{#CONTAINER.STATE}": res.ContainerState,
				"{#HOST.ID}":        res.HostID,
				"{#HOST.NAME}":      res.HostName,
			}
			entries = append(entries, entry)
		}
	}
	return entries
}

// IntervalSeconds retorna o intervalo de descoberta configurado
func (d *Discovery) IntervalSeconds() int {
	return d.cfg.IntervalSeconds
}
