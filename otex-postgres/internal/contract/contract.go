package contract

import (
	"encoding/json"
	"time"
)

type Resource struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Labels   map[string]string `json:"labels,omitempty"`
}

type Metric struct {
	Resource   Resource            `json:"resource"`
	Name       string              `json:"name"`
	Value      float64             `json:"value"`
	Type       string              `json:"type"`
	Unit       string              `json:"unit,omitempty"`
	Labels     map[string]string   `json:"labels,omitempty"`
	Timestamp  time.Time           `json:"timestamp"`
}

type TelemetryBatch struct {
	Resources []Resource    `json:"resources"`
	Metrics   []Metric      `json:"metrics"`
	Timestamp time.Time     `json:"timestamp"`
	Version   string        `json:"version"`
}

func NewBatch() *TelemetryBatch {
	return &TelemetryBatch{
		Resources: []Resource{},
		Metrics:   []Metric{},
		Timestamp: time.Now().UTC(),
		Version:   Version,
	}
}
