// Copyright (c) 2026 rsdenck
// Testes unitários para o contrato de telemetria

package contract

import (
	"testing"
	"time"
)

func TestNewBatch(t *testing.T) {
	batch := NewBatch()
	if batch.Version != Version {
		t.Errorf("versão esperada %s, obtida %s", Version, batch.Version)
	}
	if batch.Agent != AgentName {
		t.Errorf("agente esperado %s, obtido %s", AgentName, batch.Agent)
	}
	if len(batch.Resources) != 0 {
		t.Errorf("recursos devem começar vazios")
	}
	if len(batch.Metrics) != 0 {
		t.Errorf("métricas devem começar vazias")
	}
}

func TestAddResource(t *testing.T) {
	batch := NewBatch()
	res := ResourceAttributes{
		ContainerID:   "abc123",
		ContainerName: "test-container",
		HostID:        "host-1",
		HostName:      "host1",
	}
	batch.AddResource(res)

	if len(batch.Resources) != 1 {
		t.Errorf("esperado 1 recurso, obtido %d", len(batch.Resources))
	}

	// Adicionar o mesmo recurso novamente não deve duplicar
	batch.AddResource(res)
	if len(batch.Resources) != 1 {
		t.Errorf("recurso duplicado não deve ser adicionado, obtido %d", len(batch.Resources))
	}

	// Adicionar recurso diferente deve ser adicionado
	res2 := ResourceAttributes{
		ContainerID:   "def456",
		ContainerName: "test-container-2",
		HostID:        "host-1",
		HostName:      "host1",
	}
	batch.AddResource(res2)
	if len(batch.Resources) != 2 {
		t.Errorf("esperado 2 recursos, obtido %d", len(batch.Resources))
	}
}

func TestAddMetric(t *testing.T) {
	batch := NewBatch()
	res := ResourceAttributes{ContainerID: "abc123", ContainerName: "test"}
	batch.AddResource(res)

	m := Metric{
		Resource:   res,
		Name:       "container.cpu.usage",
		Value:      42.5,
		Type:       "gauge",
		Unit:       "percent",
		Timestamp:  time.Now().UTC(),
	}
	batch.AddMetric(m)

	if len(batch.Metrics) != 1 {
		t.Errorf("esperada 1 métrica, obtida %d", len(batch.Metrics))
	}
	if batch.Metrics[0].Value != 42.5 {
		t.Errorf("valor esperado 42.5, obtido %f", batch.Metrics[0].Value)
	}
}

func TestAddLog(t *testing.T) {
	batch := NewBatch()
	res := ResourceAttributes{ContainerID: "abc123", ContainerName: "test"}
	batch.AddResource(res)

	l := Log{
		Resource:     res,
		SeverityText: "error",
		Severity:     SeverityNames["error"],
		Body:         "test error message",
		Timestamp:    time.Now().UTC(),
	}
	batch.AddLog(l)

	if len(batch.Logs) != 1 {
		t.Errorf("esperado 1 log, obtido %d", len(batch.Logs))
	}
}

func TestAddTrace(t *testing.T) {
	batch := NewBatch()
	res := ResourceAttributes{ContainerID: "abc123", ContainerName: "test"}
	batch.AddResource(res)

	trace := TraceSpan{
		Resource:    res,
		TraceID:     "trace-123",
		SpanID:      "span-456",
		Name:        "test-span",
		Kind:        "internal",
		StartTime:   time.Now().UTC(),
		EndTime:     time.Now().UTC(),
		StatusCode:  "ok",
	}
	batch.AddTrace(trace)

	if len(batch.Traces) != 1 {
		t.Errorf("esperado 1 trace, obtido %d", len(batch.Traces))
	}
}
