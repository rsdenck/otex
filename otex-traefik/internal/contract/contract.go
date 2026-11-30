package contract

import (
	"encoding/json"
	"time"
)

// Resource identifica um recurso monitorado pelo OTEX Traefik.
type Resource struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"` // frontend, backend, router, service, server
	Labels   map[string]string `json:"labels,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Metric representa uma metrica coletada do Traefik.
type Metric struct {
	Resource   Resource            `json:"resource"`
	Name       string              `json:"name"`
	Value      float64             `json:"value"`
	Type       string              `json:"type"` // gauge, counter
	Unit       string              `json:"unit,omitempty"`
	Labels     map[string]string   `json:"labels,omitempty"`
	Timestamp  time.Time           `json:"timestamp"`
	Attributes map[string]string   `json:"attributes,omitempty"`
}

// Log representa um log coletado do Traefik.
type Log struct {
	Resource   Resource            `json:"resource"`
	Level      string              `json:"level"`
	Message    string              `json:"message"`
	Attributes map[string]string   `json:"attributes,omitempty"`
	Timestamp  time.Time           `json:"timestamp"`
}

// TelemetryBatch é o contrato de saida do OTEX Traefik.
type TelemetryBatch struct {
	Resources []Resource    `json:"resources"`
	Metrics   []Metric      `json:"metrics"`
	Logs      []Log         `json:"logs"`
	Timestamp time.Time     `json:"timestamp"`
	Version   string        `json:"version"`
}

// NewBatch cria um novo lote de telemetria vazio.
func NewBatch() *TelemetryBatch {
	return &TelemetryBatch{
		Resources: []Resource{},
		Metrics:   []Metric{},
		Logs:      []Log{},
		Timestamp: time.Now().UTC(),
		Version:   Version,
	}
}

// MarshalJSON serializa o lote para JSON.
func (b *TelemetryBatch) MarshalJSON() ([]byte, error) {
	type Alias TelemetryBatch
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(b),
	})
}
