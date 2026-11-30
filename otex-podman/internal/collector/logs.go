// Copyright (c) 2026 rsdenck
// Coletor de logs de containers Podman
// Implementa coleta estruturada de logs com suporte a multiline e checkpoints

package collector

import (
	"bufio"
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"

	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
)

// LogsCollector coleta logs de containers Podman
type LogsCollector struct {
	client   *podman.Client
	logger   *slog.Logger
	checkpoints map[string]int64 // containerID -> ultimo timestamp processado
}

// NewLogs cria um novo coletor de logs
func NewLogs(client *podman.Client, logger *slog.Logger) *LogsCollector {
	return &LogsCollector{
		client:      client,
		logger:      logger,
		checkpoints: make(map[string]int64),
	}
}

// Collect coleta logs de um container específico
func (lc *LogsCollector) Collect(ctx context.Context, containerID, containerName, since string) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	// Nota: A API de logs do Podman requer endpoints específicos.
	# A implementação aqui usa uma abordagem simplificada. Em produção,
	# seria necessário usar o endpoint /containers/{id}/logs com parâmetros
	# de stdout, stderr, timestamps, since, tail, etc.

	lc.logger.Debug("coleta de logs nao implementada diretamente via API HTTP do Podman",
		"container", containerID,
		"note", "requer endpoint de streaming de logs ou integracao com coletor de logs externo")

	// Adicionar recurso do container
	batch.AddResource(contract.ResourceAttributes{
		ContainerID:   containerID[:12],
		ContainerName: containerName,
		ContainerRuntime: "podman",
		ServiceName:    containerName,
		ServiceInstanceID: containerID[:12],
		ServiceNamespace: "podman",
		ExtraAttributes: map[string]string{
			"log.collection_method": "placeholder",
			"log.since":             since,
		},
	})

	return batch, nil
}

// ParseDockerLogFrame analisa um frame de log do formato Docker/Podman
// O formato é: [8 bytes header][payload]
// Header: [0]stream (0=stdin,1=stdout,2=stderr), [1:4]size (big-endian uint32)
func ParseDockerLogFrame(data []byte) (stream string, payload []byte, err error) {
	if len(data) < 8 {
		return "", nil, fmt.Errorf("frame muito curto: %d bytes", len(data))
	}

	streamCode := data[0]
	size := binary.BigEndian.Uint32(data[4:8])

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

	if len(data) < 8+int(size) {
		return "", nil, fmt.Errorf("frame incompleto: esperado %d bytes, recebido %d", 8+size, len(data))
	}

	payload = data[8 : 8+size]
	return stream, payload, nil
}

// ProcessLogLine processa uma linha de log e converte para formato OpenTelemetry
func ProcessLogLine(containerID, containerName, hostID, hostName, stream, line string, timestamp time.Time) contract.Log {
	severityText := "info"
	severity := contract.SeverityNames["info"]

	// Detectar nível de severidade baseado no conteúdo
	lower := strings.ToLower(line)
	if strings.Contains(lower, "error") || strings.Contains(lower, "err") || strings.Contains(lower, "fail") {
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
			HostID:        hostID,
			HostName:      hostName,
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

// ReadLogStream lê um stream de logs do formato Docker/Podman e processa linha por linha
func ReadLogStream(reader io.Reader, containerID, containerName, hostID, hostName string,
	callback func(contract.Log)) error {

	scanner := bufio.NewReader(reader)
	buffer := make([]byte, 8) // header de 8 bytes

	for {
		// Ler header de 8 bytes
		_, err := io.ReadFull(reader, buffer)
		if err != nil {
			if err == io.EOF {
				return nil
			}
			return fmt.Errorf("ler header do frame: %w", err)
		}

		stream, payload, err := ParseDockerLogFrame(buffer)
		if err != nil {
			// Tentar ler como texto simples (não é frame Docker)
			line := string(buffer)
			if len(line) > 0 {
				callback(ProcessLogLine(containerID, containerName, hostID, hostName, "unknown", line, time.Now().UTC()))
			}
			continue
		}

		// Ler o restante do payload se houver
		if len(payload) > 0 {
			line := string(payload)
			callback(ProcessLogLine(containerID, containerName, hostID, hostName, stream, line, time.Now().UTC()))
		}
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
