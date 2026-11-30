// Copyright (c) 2026 rsdenck
// Coletor de eventos do ciclo de vida do Podman

package collector

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// EventsCollector coleta eventos de ciclo de vida do Podman
type EventsCollector struct {
	client *podman.Client
	logger *slog.Logger
}

// NewEvents cria um novo coletor de eventos
func NewEvents(client *podman.Client, logger *slog.Logger) *EventsCollector {
	return &EventsCollector{
		client: client,
		logger: logger,
	}
}

// Collect coleta eventos recentes do Podman
// Nota: A implementação real usaria o endpoint /events com streaming.
// Esta versão coleta eventos simulados baseados na inspeção de containers.
func (ec *EventsCollector) Collect(ctx context.Context, hostID, hostName string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	ec.logger.Info("coleta de eventos via streaming nao implementada nesta versao",
		"note", "usar client.WatchEvents para eventos em tempo real")

	// Adicionar recurso do host para eventos
	batch.AddResource(contract.ResourceAttributes{
		HostID:        hostID,
		HostName:      hostName,
		HostType:      "linux",
		ContainerRuntime: "podman",
		ServiceName:    "podman-events",
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"event.collection_method": "placeholder",
			"event.source":            "podman.socket",
		},
	})

	return batch, nil
}

// ProcessEvent converte um evento do Podman para formato OpenTelemetry Log
func ProcessEvent(event podman.Event, hostID, hostName string) contract.Log {
	severityText := "info"
	severity := contract.SeverityNames["info"]

	// Mapear status do evento para severidade
	switch event.Status {
	case "die", "kill", "destroy", "remove", "error":
		severityText = "error"
		severity = contract.SeverityNames["error"]
	case "stop", "pause":
		severityText = "warn"
		severity = contract.SeverityNames["warn"]
	case "start", "restart", "unpause":
		severityText = "info"
		severity = contract.SeverityNames["info"]
	}

	containerID := ""
	containerName := ""
	if actor, ok := event.Actor["ID"]; ok {
		if id, ok := actor.(string); ok {
			containerID = id[:12]
		}
	}
	if actor, ok := event.Actor["name"]; ok {
		if name, ok := actor.(string); ok {
			containerName = name
		}
	}

	return contract.Log{
		Resource: contract.ResourceAttributes{
			ContainerID:   containerID,
			ContainerName: containerName,
			HostID:        hostID,
			HostName:      hostName,
			ContainerRuntime: "podman",
			ServiceName:    "podman-events",
			ServiceNamespace: "podman",
			ExtraAttributes: map[string]string{
				"event.type":     event.Type,
				"event.status":   event.Status,
				"event.id":       event.ID,
				"event.scope":    event.Scope,
				"event.time":     fmt.Sprintf("%d", event.Time),
				"event.time_nano": fmt.Sprintf("%d", event.TimeNano),
			},
		},
		Timestamp:    time.Unix(event.Time, 0),
		ObservedTime: time.Now().UTC(),
		SeverityText: severityText,
		Severity:     severity,
		Body:         fmt.Sprintf("podman event: %s %s on %s", event.Type, event.Status, event.ID),
		Attributes: map[string]string{
			"event.type":   event.Type,
			"event.status": event.Status,
			"event.id":     event.ID,
		},
	}
}
