// Copyright (c) 2026 rsdenck
// Testes unitários para coletor de métricas

package collector

import (
	"testing"
	"time"

	"otex-podman/internal/contract"
)

func TestContainerMetricsBuild(t *testing.T) {
	cm := ContainerMetrics{
		ContainerID:       "abc123def456",
		ContainerName:     "test-container",
		CPUPercent:        42.5,
		MemUsage:          1024 * 1024 * 256, // 256 MB
		MemLimit:          1024 * 1024 * 512, // 512 MB
		MemUtilization:    50.0,              // 256/512 = 50%
		Timestamp:         time.Now().UTC(),
	}

	resource := cm.Resource()
	if resource.ContainerName != "test-container" {
		t.Errorf("nome do container esperado test-container, obtido %s", resource.ContainerName)
	}

	metrics := cm.Metrics()
	if len(metrics) == 0 {
		t.Error("deveria haver métricas")
	}

	// Verificar métrica de CPU
	cpuFound := false
	for _, m := range metrics {
		if m.Name == contract.MetricNames["container.cpu.usage"] {
			cpuFound = true
			if m.Value != 42.5 {
				t.Errorf("valor CPU esperado 42.5, obtido %f", m.Value)
			}
			if m.Unit != contract.UnitNames["percent"] {
				t.Errorf("unidade CPU esperado percent, obtido %s", m.Unit)
			}
		}
	}
	if !cpuFound {
		t.Error("métrica de CPU não encontrada")
	}

	// Verificar métrica de memória
	memFound := false
	for _, m := range metrics {
		if m.Name == contract.MetricNames["container.memory.usage"] {
			memFound = true
			if m.Value != float64(cm.MemUsage) {
				t.Errorf("valor memória esperado %d, obtido %f", cm.MemUsage, m.Value)
			}
		}
	}
	if !memFound {
		t.Error("métrica de memória não encontrada")
	}

	// Verificar utilização de memória (deveria ser 50%)
	memUtilFound := false
	for _, m := range metrics {
		if m.Name == contract.MetricNames["container.memory.utilization"] {
			memUtilFound = true
			if m.Value != 50.0 {
				t.Errorf("utilização memória esperado 50.0, obtido %f", m.Value)
			}
		}
	}
	if !memUtilFound {
		t.Error("métrica de utilização de memória não encontrada")
	}
}

func TestIsHealthy(t *testing.T) {
	cm := ContainerMetrics{HealthStatus: "healthy"}
	if !cm.IsHealthy() {
		t.Error("container saudável deveria retornar true")
	}

	cm2 := ContainerMetrics{HealthStatus: "unhealthy"}
	if cm2.IsHealthy() {
		t.Error("container não saudável deveria retornar false")
	}

	cm3 := ContainerMetrics{HealthStatus: ""}
	if !cm3.IsHealthy() {
		t.Error("container sem status deveria ser considerado saudável")
	}
}
