package exporter

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

func TestBuildOTLPPayload(t *testing.T) {
	payload, err := BuildOTLPPayload(testBatch())
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.ResourceMetrics) != 1 {
		t.Fatalf("unexpected resource metrics: %#v", payload.ResourceMetrics)
	}
	resource := payload.ResourceMetrics[0]
	attributes := map[string]string{}
	for _, attr := range resource.Resource["attributes"].([]otlpAttribute) {
		if attr.Value.StringValue != nil {
			attributes[attr.Key] = *attr.Value.StringValue
		}
	}
	if attributes["service.name"] != "otex-podman" || attributes["contract_version"] != contract.ContractVersion {
		t.Fatalf("unexpected resource attributes: %#v", attributes)
	}
	metrics := resource.ScopeMetrics[0].Metrics
	if len(metrics) != 4 {
		t.Fatalf("expected 4 numeric metrics, got %d: %#v", len(metrics), metrics)
	}
	found := false
	for _, metric := range metrics {
		if metric.Name == "podman_container_cpu_percent" {
			found = true
			point := metric.Gauge.DataPoints[0]
			if point.AsDouble != 1.5 {
				t.Fatalf("unexpected value: %v", point.AsDouble)
			}
			for _, attr := range point.Attributes {
				if attr.Key == "resource_id" && *attr.Value.StringValue == "cid1" {
					return
				}
			}
			t.Fatalf("resource_id attribute missing: %#v", point.Attributes)
		}
	}
	if !found {
		t.Fatal("cpu_percent metric missing")
	}
}

func TestBuildOTLPPayloadRejectsEmptyBatch(t *testing.T) {
	batch := contract.NewBatch()
	obs := contract.NewObservation("host", "host", "node")
	obs.Set("api_error", contract.TypeInfo, "string", "")
	batch.MergeObservation(obs)
	if _, err := BuildOTLPPayload(batch); err == nil {
		t.Fatal("expected error for batch without numeric metrics")
	}
}

func TestOTLPExporterPostsJSON(t *testing.T) {
	var gotContentType string
	var payload map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotContentType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Errorf("invalid OTLP JSON: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	ex := NewOTLP(config.OTLPConfig{Endpoint: server.URL, Headers: map[string]string{"X-OTEX-Token": "t"}}, exporterLogger())
	if err := ex.Export(context.Background(), testBatch()); err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	if gotContentType != "application/json" {
		t.Fatalf("unexpected content type: %s", gotContentType)
	}
	if _, ok := payload["resourceMetrics"]; !ok {
		t.Fatalf("missing resourceMetrics: %#v", payload)
	}
	if err := ex.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestRenderPrometheusAndOTLPUseStableNames(t *testing.T) {
	rendered := string(RenderPrometheus(testBatch()))
	if !strings.Contains(rendered, "podman_container_cpu_percent") {
		t.Fatalf("unexpected Prometheus name: %s", rendered)
	}
	payload, err := BuildOTLPPayload(testBatch())
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, metric := range payload.ResourceMetrics[0].ScopeMetrics[0].Metrics {
		names[metric.Name] = true
	}
	if !names["podman_container_cpu_percent"] {
		t.Fatalf("unexpected OTLP names: %#v", names)
	}
}
