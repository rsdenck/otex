// Copyright (c) 2026 rsdenck
// Contrato de telemetria entre OTEX e ZT (Zabbix Templates)
// Define os nomes de métricas, tipos, unidades, resource attributes e semantic conventions
// conforme as especificações oficiais do OpenTelemetry

package contract

import (
	"time"
)

// ResourceAttributes define os atributos de recurso OpenTelemetry
type ResourceAttributes struct {
	// Atributos de host
	HostID       string `json:"host.id"`
	HostName     string `json:"host.name"`
	HostType     string `json:"host.type"`
	HostImage    string `json:"host.image.id"`
	HostArch     string `json:"host.arch"`
	HostOS       string `json:"host.os.name"`
	HostOSFamily string `json:"host.os.family"`

	// Atributos de container
	ContainerID    string `json:"container.id"`
	ContainerName  string `json:"container.name"`
	ContainerImage string `json:"container.image.name"`
	ContainerImageTag string `json:"container.image.tag"`
	ContainerState string `json:"container.state"`
	ContainerStatus string `json:"container.status"`
	ContainerCreated string `json:"container.created"`

	// Atributos de runtime
	ContainerRuntime string `json:"container.runtime"`
	ContainerRuntimeVersion string `json:"container.runtime.version"`

	// Atributos de rede
	ContainerNetworkName string `json:"container.network.name"`
	ContainerNetworkID   string `json:"container.network.id"`

	// Atributos de serviço (semantic conventions)
	ServiceName      string `json:"service.name"`
	ServiceVersion   string `json:"service.version"`
	ServiceInstanceID string `json:"service.instance.id"`
	ServiceNamespace string `json:"service.namespace"`

	// Atributos de processo
	ProcessCommand  string `json:"process.command"`
	ProcessCommandLine string `json:"process.command_line"`
	ProcessPID      int    `json:"process.pid"`
	ProcessExecutableName string `json:"process.executable.name"`
	ProcessExecutablePath string `json:"process.executable.path"`

	// Atributos adicionais customizados
	ExtraAttributes map[string]string `json:"extra_attributes,omitempty"`
}

// Metric representa uma métrica OpenTelemetry
type Metric struct {
	Resource   ResourceAttributes `json:"resource"`
	Name       string             `json:"name"`
	Value      float64            `json:"value"`
	Type       string             `json:"type"` // gauge, counter, histogram
	Unit       string             `json:"unit"`
	Labels     map[string]string  `json:"labels,omitempty"`
	Timestamp  time.Time          `json:"timestamp"`
	Attributes map[string]string  `json:"attributes,omitempty"`
}

// Log representa um log OpenTelemetry
type Log struct {
	Resource     ResourceAttributes `json:"resource"`
	Timestamp    time.Time          `json:"timestamp"`
	ObservedTime time.Time          `json:"observed_time"`
	SeverityText string             `json:"severity_text"`
	Severity     int                `json:"severity"`
	Body         string             `json:"body"`
	Attributes   map[string]string  `json:"attributes,omitempty"`
	TraceID      string             `json:"trace_id,omitempty"`
	SpanID       string             `json:"span_id,omitempty"`
}

// TraceSpan representa um span de trace OpenTelemetry
type TraceSpan struct {
	Resource      ResourceAttributes `json:"resource"`
	TraceID       string             `json:"trace_id"`
	SpanID        string             `json:"span_id"`
	ParentSpanID  string             `json:"parent_span_id,omitempty"`
	TraceState    string             `json:"trace_state,omitempty"`
	Name          string             `json:"name"`
	Kind          string             `json:"kind"` // internal, server, client, producer, consumer
	StartTime     time.Time          `json:"start_time"`
	EndTime       time.Time          `json:"end_time"`
	StatusCode    string             `json:"status_code"` // ok, error, unset
	StatusMessage string             `json:"status_message,omitempty"`
	Attributes    map[string]string  `json:"attributes,omitempty"`
	Events        []TraceEvent       `json:"events,omitempty"`
	Links         []TraceLink        `json:"links,omitempty"`
}

// TraceEvent representa um evento dentro de um span
type TraceEvent struct {
	Time      time.Time          `json:"time"`
	Name      string             `json:"name"`
	Attributes map[string]string `json:"attributes,omitempty"`
}

// TraceLink representa um link entre spans
type TraceLink struct {
	TraceID string `json:"trace_id"`
	SpanID  string `json:"span_id"`
	Flags   uint   `json:"flags"`
}

// TelemetryBatch representa um lote de telemetria completo
type TelemetryBatch struct {
	Resources []ResourceAttributes   `json:"resources"`
	Metrics   []Metric               `json:"metrics"`
	Logs      []Log                  `json:"logs"`
	Traces    []TraceSpan            `json:"traces"`
	Timestamp time.Time              `json:"timestamp"`
	Version   string                 `json:"version"`
	Agent     string                 `json:"agent"`
}

// NewBatch cria um novo lote de telemetria vazio
func NewBatch() *TelemetryBatch {
	return &TelemetryBatch{
		Resources: []ResourceAttributes{},
		Metrics:   []Metric{},
		Logs:      []Log{},
		Traces:    []TraceSpan{},
		Timestamp: time.Now().UTC(),
		Version:   Version,
		Agent:     AgentName,
	}
}

// AddResource adiciona um recurso ao lote se ainda não existir
func (b *TelemetryBatch) AddResource(res ResourceAttributes) {
	for _, r := range b.Resources {
		if r.ContainerID == res.ContainerID && r.HostID == res.HostID {
			return // já existe
		}
	}
	b.Resources = append(b.Resources, res)
}

// AddMetric adiciona uma métrica ao lote
func (b *TelemetryBatch) AddMetric(m Metric) {
	b.Metrics = append(b.Metrics, m)
}

// AddLog adiciona um log ao lote
func (b *TelemetryBatch) AddLog(l Log) {
	b.Logs = append(b.Logs, l)
}

// AddTrace adiciona um span de trace ao lote
func (b *TelemetryBatch) AddTrace(t TraceSpan) {
	b.Traces = append(b.Traces, t)
}

// MetricNames define os nomes padronizados de métricas do otex-podman
var MetricNames = map[string]string{
	"container.state":              "container.state",
	"container.cpu.usage":          "container.cpu.usage",
	"container.cpu.throttled":      "container.cpu.throttled",
	"container.memory.usage":       "container.memory.usage",
	"container.memory.limit":       "container.memory.limit",
	"container.memory.utilization": "container.memory.utilization",
	"container.network.rx.bytes":   "container.network.rx.bytes",
	"container.network.tx.bytes":   "container.network.tx.bytes",
	"container.network.rx.packets": "container.network.rx.packets",
	"container.network.tx.packets": "container.network.tx.packets",
	"container.network.rx.errors":  "container.network.rx.errors",
	"container.network.tx.errors":  "container.network.tx.errors",
	"container.network.rx.dropped": "container.network.rx.dropped",
	"container.network.tx.dropped": "container.network.tx.dropped",
	"container.io.read.bytes":      "container.io.read.bytes",
	"container.io.write.bytes":     "container.io.write.bytes",
	"container.process.count":      "container.process.count",
	"container.restart.count":      "container.restart.count",
	"container.uptime":             "container.uptime",
	"container.exit.code":          "container.exit.code",
	"container.oom.count":          "container.oom.count",
	"container.health.status":      "container.health.status",
}

// UnitNames define as unidades padronizadas
var UnitNames = map[string]string{
	"boolean":   "boolean",
	"percent":   "percent",
	"bytes":     "bytes",
	"count":     "count",
	"seconds":   "seconds",
	"nanoseconds": "nanoseconds",
}

// SeverityNames mapeia níveis de severidade para OpenTelemetry
var SeverityNames = map[string]int{
	"trace":  1,
	"debug":  2,
	"info":   3,
	"warn":   4,
	"error":  5,
	"fatal":  6,
}
