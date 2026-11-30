// Copyright (c) 2026 rsdenck
// Coletor de logs de containers Podman
// Implementa coleta estruturada de logs com suporte a multiline, checkpoints e streaming

package collector

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// LogsCollector coleta logs de containers Podman via API de streaming
type LogsCollector struct {
	client      *podman.Client
	logger      *slog.Logger
	checkpoints map[string]int64 // containerID -> ultimo timestamp processado (Unix nano)
}

// NewLogs cria um novo coletor de logs
func NewLogs(client *podman.Client, logger *slog.Logger) *LogsCollector {
	return &LogsCollector{
		client:      client,
		logger:      logger,
		checkpoints: make(map[string]int64),
	}
}

// Collect coleta logs de um container específico desde o último checkpoint
func (lc *LogsCollector) Collect(ctx context.Context, containerID, containerName, since string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	// Fazer requisição de logs para o Podman
	req, err := http.NewRequestWithContext(ctx, "GET",
		fmt.Sprintf("http://localhost/containers/%s/logs?stdout=1&stderr=1&timestamps=1&follow=0&tail=100&since=%s",
			containerID, since), nil)
	if err != nil {
		return nil, fmt.Errorf("criar requisicao de logs: %w", err)
	}
	req.Host = lc.client.SocketPath()

	resp, err := lc.client.HTTPClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("executar requisicao de logs: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erro HTTP %d: %s", resp.StatusCode, string(body))
	}

	// Determinar se é stream no formato Docker/Podman (8 bytes header) ou texto puro
	contentType := resp.Header.Get("Content-Type")
	isDockerStream := strings.Contains(contentType, "application/vnd.docker.raw-stream")

	reader := bufio.NewReader(resp.Body)
	lastTimestamp := time.Now().UTC()
	logCount := 0

	for {
		select {
		case <-ctx.Done():
			return batch, nil
		default:
			var logEntry contract.Log
			var err error

			if isDockerStream {
				logEntry, err = lc.readDockerLogFrame(reader, containerID, containerName)
			} else {
				logEntry, err = lc.readPlainLogLine(reader, containerID, containerName)
			}

			if err != nil {
				if err == io.EOF {
					break
				}
				lc.logger.Warn("erro ao ler linha de log", "container", containerName, "error", err)
				break
			}

			if logEntry.Body != "" {
				batch.AddLog(logEntry)
				logCount++
				if logEntry.Timestamp.After(lastTimestamp) {
					lastTimestamp = logEntry.Timestamp
				}
			}
		}
	}

	// Salvar checkpoint
	lc.SetCheckpoint(containerID, lastTimestamp.UnixNano())

	batch.AddResource(contract.ResourceAttributes{
		ContainerID:   containerID[:12],
		ContainerName: containerName,
		ContainerRuntime: "podman",
		ServiceName:    containerName,
		ServiceInstanceID: containerID[:12],
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"log.collection_method": "podman_api_streaming",
			"log.count":             fmt.Sprintf("%d", logCount),
			"log.last_timestamp":    lastTimestamp.Format(time.RFC3339),
		},
	})

	lc.logger.Debug("logs coletados",
		"container", containerName,
		"count", logCount,
		"last_timestamp", lastTimestamp.Format(time.RFC3339))

	return batch, nil
}

// readDockerLogFrame lê um frame no formato Docker/Podman (8 bytes header + payload)
func (lc *LogsCollector) readDockerLogFrame(reader *bufio.Reader, containerID, containerName string) (contract.Log, error) {
	header := make([]byte, 8)
	_, err := io.ReadFull(reader, header)
	if err != nil {
		return contract.Log{}, err
	}

	streamCode := header[0]
	size := binary.BigEndian.Uint32(header[4:8])

	var stream string
	switch streamCode {
	case 0:
		stream = "stdin"
	case 1:
		stream = "stdout"
	case 2:
		stream = "stderr"
	default:
		stream = "unknown"
	}

	payload := make([]byte, size)
	_, err = io.ReadFull(reader, payload)
	if err != nil {
		return contract.Log{}, err
	}

	timestamp := time.Now().UTC()
	// Se o payload começa com timestamp (formato RFC3339), extrair
	payloadStr := strings.TrimRight(string(payload), "\r\n")
	if idx := strings.IndexByte(payloadStr, ' '); idx > 0 {
		if ts, err := time.Parse(time.RFC3339Nano, payloadStr[:idx]); err == nil {
			timestamp = ts
			payloadStr = payloadStr[idx+1:]
		}
	}

	return ProcessLogLine(containerID, containerName, stream, payloadStr, timestamp), nil
}

// readPlainLogLine lê uma linha de texto puro (não formato Docker stream)
func (lc *LogsCollector) readPlainLogLine(reader *bufio.Reader, containerID, containerName string) (contract.Log, error) {
	line, err := reader.ReadString('\n')
	if err != nil {
		return contract.Log{}, err
	}

	timestamp := time.Now().UTC()
	line = strings.TrimRight(line, "\r\n")

	return ProcessLogLine(containerID, containerName, "stdout", line, timestamp), nil
}

// ProcessLogLine processa uma linha de log e converte para formato OpenTelemetry
func ProcessLogLine(containerID, containerName, stream, line string, timestamp time.Time) contract.Log {
	severityText := "info"
	severity := contract.SeverityNames["info"]

	// Detectar nível de severidade baseado no conteúdo
	lower := strings.ToLower(line)
	if strings.Contains(lower, "error") || strings.Contains(lower, "err") || strings.Contains(lower, "fail") ||
		strings.Contains(lower, "exception") || strings.Contains(lower, "critical") {
		severityText = "error"
		severity = contract.SeverityNames["error"]
	} else if strings.Contains(lower, "warn") || strings.Contains(lower, "warning") {
		severityText = "warn"
		severity = contract.SeverityNames["warn"]
	} else if strings.Contains(lower, "debug") {
		severityText = "debug"
		severity = contract.SeverityNames["debug"]
	} else if strings.Contains(lower, "fatal") || strings.Contains(lower, "panic") {
		severityText = "fatal"
		severity = contract.SeverityNames["fatal"]
	}

	// Remover possíveis quebras de linha
	body := strings.TrimRight(line, "\r\n")

	return contract.Log{
		Resource: contract.ResourceAttributes{
			ContainerID:   containerID[:12],
			ContainerName: containerName,
			ContainerRuntime: "podman",
			ServiceName:    containerName,
			ServiceInstanceID: containerID[:12],
			ServiceNamespace: "podman",
			ExtraAttributes: map[string]string{
				"log.stream": stream,
			},
		},
		Timestamp:    timestamp,
		ObservedTime: time.Now().UTC(),
		SeverityText: severityText,
		Severity:     severity,
		Body:         body,
		Attributes: map[string]string{
			"container.id":   containerID[:12],
			"container.name": containerName,
			"log.stream":     stream,
		},
	}
}

// GetCheckpoint retorna o último checkpoint salvo para um container
func (lc *LogsCollector) GetCheckpoint(containerID string) int64 {
	return lc.checkpoints[containerID]
}

// SetCheckpoint salva o checkpoint para um container
func (lc *LogsCollector) SetCheckpoint(containerID string, timestamp int64) {
	lc.checkpoints[containerID] = timestamp
}

// CollectAll coleta logs de todos os containers
func (lc *LogsCollector) CollectAll(ctx context.Context, containers []podman.Container, since string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	for _, container := range containers {
		containerName := container.CleanName()
		containerBatch, err := lc.Collect(ctx, container.ID, containerName, since)
		if err != nil {
			lc.logger.Warn("falha ao coletar logs", "container", containerName, "error", err)
			continue
		}
		// Mesclar recursos e logs
		for _, res := range containerBatch.Resources {
			batch.AddResource(res)
		}
		batch.Logs = append(batch.Logs, containerBatch.Logs...)
	}

	return batch, nil
}
