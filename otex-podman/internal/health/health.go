// Copyright (c) 2026 rsdenck
// Health Manager - health e readiness checks do otex-podman

package health

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"otex-podman/internal/podman"
)

// Health gerencia health e readiness checks
type Health struct {
	client   *podman.Client
	logger   *slog.Logger
	checks   map[string]HealthCheck
}

// HealthCheck é uma função de verificação de saúde
type HealthCheck func(ctx context.Context) error

// New cria um novo health manager
func New(client *podman.Client, logger *slog.Logger) *Health {
	return &Health{
		client: client,
		logger: logger,
		checks: make(map[string]HealthCheck),
	}
}

// Register registra um health check
func (h *Health) Register(name string, check HealthCheck) {
	h.checks[name] = check
}

// Run executa todos os health checks e retorna o resultado
func (h *Health) Run(ctx context.Context) map[string]bool {
	results := make(map[string]bool)
	for name, check := range h.checks {
		err := check(ctx)
		results[name] = (err == nil)
		if err != nil {
			h.logger.Warn("health check falhou", "check", name, "error", err)
		}
	}
	return results
}

// Healthy retorna true se todos os checks passaram
func (h *Health) Healthy(results map[string]bool) bool {
	for _, ok := range results {
		if !ok {
			return false
		}
	}
	return true
}

// Handler retorna um handler HTTP para o endpoint /health
func (h *Health) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		results := h.Run(ctx)
		healthy := h.Healthy(results)

		status := http.StatusOK
		if !healthy {
			status = http.StatusServiceUnavailable
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)

		response := map[string]interface{}{
			"status":   "ok",
			"healthy":  healthy,
			"checks":   results,
			"timestamp": time.Now().UTC().Format(time.RFC3339),
		}
		if !healthy {
			response["status"] = "unhealthy"
		}

		_ = json.NewEncoder(w).Encode(response)
	}
}
