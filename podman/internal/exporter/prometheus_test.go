package exporter

import (
	"context"
	"strings"
	"testing"

	"github.com/otex/otex-podman/internal/config"
)

func TestRenderPrometheusIncludesEveryObservation(t *testing.T) {
	rendered := string(RenderPrometheus(testBatch()))
	for _, want := range []string{
		"# TYPE podman_container_cpu_percent gauge",
		"podman_container_cpu_percent{context=\"podman-node\",entity=\"container\",id=\"cid1\"",
		"podman_container_cpu_percent{context=\"podman-node\",entity=\"container\",id=\"cid2\"",
		"podman_container_memory_usage_bytes{context=\"podman-node\",entity=\"container\",id=\"cid1\"",
		"podman_host_api_available{context=\"podman-node\",entity=\"host\",id=\"host\"",
		"# TYPE podman_host_api_error_info gauge",
		"podman_host_api_error_info{context=\"podman-node\",entity=\"host\",id=\"host\"",
	} {
		if !strings.Contains(rendered, want) {
			t.Errorf("rendered output missing %q\n%s", want, rendered)
		}
	}
	if strings.Count(rendered, "podman_container_cpu_percent{") != 2 {
		t.Fatalf("expected two cpu_percent samples:\n%s", rendered)
	}
}

func TestPrometheusHandlerServesLastBatch(t *testing.T) {
	ex := NewPrometheus(config.PrometheusConfig{Listen: "127.0.0.1:0", Path: "/metrics"}, exporterLogger())
	if err := ex.Export(context.Background(), testBatch()); err != nil {
		t.Fatal(err)
	}
	body := string(RenderPrometheus(ex.current))
	if !strings.Contains(body, "podman_container_cpu_percent") {
		t.Fatalf("unexpected body: %s", body)
	}
}
