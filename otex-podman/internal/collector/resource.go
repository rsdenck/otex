// Copyright (c) 2026 rsdenck
// Coletor de observabilidade de recursos (cgroups, limites, OOM, etc.)

package collector

import (
	"context"
	"log/slog"
	"time"

	"otex-podman/internal/contract"
)

// ResourceCollector coleta informações de recursos dos containers
type ResourceCollector struct {
	logger *slog.Logger
}

// NewResource cria um novo coletor de recursos
func NewResource(logger *slog.Logger) *ResourceCollector {
	return &ResourceCollector{
		logger: logger,
	}
}

// Collect coleta informações de recursos dos containers
func (rc *ResourceCollector) Collect(ctx context.Context, containerID, containerName string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	rc.logger.Info("coleta de recursos cgroups nao implementada nesta versao",
		"container", containerID,
		"note", "requer acesso aos arquivos de cgroup do container")

	// Adicionar recurso base
	batch.AddResource(contract.ResourceAttributes{
		ContainerID:   containerID[:12],
		ContainerName: containerName,
		ContainerRuntime: "podman",
		ServiceName:    containerName,
		ServiceInstanceID: containerID[:12],
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"resource.collection_method": "placeholder",
			"resource.timestamp":         time.Now().UTC().Format(time.RFC3339),
		},
	})

	return batch, nil
}
