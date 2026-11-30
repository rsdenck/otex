package contract

import (
	"encoding/json"
	"testing"
	"time"
)

func TestNewBatch(t *testing.T) {
	batch := NewBatch()
	if batch == nil {
		t.Fatal("NewBatch() retornou nil")
	}
	if batch.Version != Version {
		t.Errorf("versao esperada %s, obteve %s", Version, batch.Version)
	}
	if len(batch.Resources) != 0 {
		t.Error("batch deve iniciar sem recursos")
	}
	if len(batch.Metrics) != 0 {
		t.Error("batch deve iniciar sem metricas")
	}
	if len(batch.Logs) != 0 {
		t.Error("batch deve iniciar sem logs")
	}
	if batch.Timestamp.IsZero() {
		t.Error("timestamp nao pode ser zero")
	}
}

func TestBatchMarshalJSON(t *testing.T) {
	batch := NewBatch()
	batch.Resources = append(batch.Resources, Resource{
		ID:   "traefik",
		Type: "api",
		Labels: map[string]string{"endpoint": "/api/overview"},
	})
	batch.Metrics = append(batch.Metrics, Metric{
		Resource: Resource{ID: "traefik", Type: "api"},
		Name:     "uptime",
		Value:    3600,
		Type:     "counter",
		Unit:     "seconds",
		Timestamp: time.Now().UTC(),
	})

	data, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("json.Marshal() retornou erro: %v", err)
	}
	if len(data) == 0 {
		t.Fatal("JSON nao pode estar vazio")
	}
}
