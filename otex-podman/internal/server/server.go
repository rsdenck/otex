// Copyright (c) 2026 rsdenck
// Servidor HTTP principal do otex-podman
// Expõe endpoints para o Zabbix HTTP Agent e health checks

package server

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"otex-podman/internal/health"
	"otex-podman/internal/podman"
)

// Server é o servidor HTTP do otex-podman
type Server struct {
	listenAddr string
	health     *health.Health
	podman     *podman.Client
	logger     *slog.Logger
	httpServer *http.Server
}

// New cria um novo servidor HTTP
func New(listenAddr string, h *health.Health, client *podman.Client, logger *slog.Logger) *Server {
	mux := http.NewServeMux()

	// Endpoint de health check
	mux.HandleFunc("/health", h.Handler())

	// Endpoint de métricas para o Zabbix HTTP Agent
	mux.HandleFunc("/metrics", handleMetrics(client, logger))

	// Endpoint de descoberta LLD
	mux.HandleFunc("/discovery/containers", handleDiscovery(client, logger))

	// Endpoint de informações do agente
	mux.HandleFunc("/", handleInfo(logger))

	return &Server{
		listenAddr: listenAddr,
		health:     h,
		podman:     client,
		logger:     logger,
		httpServer: &http.Server{
			Addr:         listenAddr,
			Handler:      mux,
			ReadTimeout:  15 * time.Second,
			WriteTimeout: 15 * time.Second,
			IdleTimeout:  60 * time.Second,
		},
	}
}

// ListenAndServe inicia o servidor HTTP
func (s *Server) ListenAndServe() error {
	s.logger.Info("servidor HTTP escutando", "address", s.listenAddr)
	return s.httpServer.ListenAndServe()
}

// Shutdown desliga o servidor HTTP graciosamente
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// handleMetrics retorna métricas em formato simples para o Zabbix HTTP Agent
func handleMetrics(client *podman.Client, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		containers, err := client.ListContainers(ctx)
		if err != nil {
			logger.Error("falha ao listar containers para metrics", "error", err)
			http.Error(w, "erro ao coletar metricas", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		type containerMetric struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Image     string `json:"image"`
			State     string `json:"state"`
			Status    string `json:"status"`
			Created   int64  `json:"created"`
			Restarts  int    `json:"restarts"`
		}

		var metrics []containerMetric
		for _, c := range containers {
			metrics = append(metrics, containerMetric{
				ID:      c.ID[:12],
				Name:    c.CleanName(),
				Image:   c.Image,
				State:   c.State,
				Status:  c.Status,
				Created: c.Created,
				Restarts: c.RestartCount,
			})
		}

		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"containers": metrics,
			"count":      len(metrics),
			"timestamp":  time.Now().UTC().Unix(),
		})
	}
}

// handleDiscovery retorna descoberta LLD para o Zabbix
func handleDiscovery(client *podman.Client, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		containers, err := client.ListContainers(ctx)
		if err != nil {
			logger.Error("falha ao listar containers para discovery", "error", err)
			http.Error(w, "erro ao fazer discovery", http.StatusInternalServerError)
			return
		}

		type lldEntry struct {
			ContainerID   string `json:"{#CONTAINER.ID}"`
			ContainerName string `json:"{#CONTAINER.NAME}"`
			ContainerImage string `json:"{#CONTAINER.IMAGE}"`
			ContainerState string `json:"{#CONTAINER.STATE}"`
		}

		var entries []lldEntry
		for _, c := range containers {
			name := c.CleanName()
			entries = append(entries, lldEntry{
				ContainerID:   c.ID[:12],
				ContainerName: name,
				ContainerImage: c.Image,
				ContainerState: c.State,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"data": entries,
		})
	}
}

// handleInfo retorna informações sobre o agente
func handleInfo(logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		info := map[string]interface{}{
			"name":        "otex-podman",
			"version":     "v0.1.0",
			"description": "Agente OTEX para monitoramento de containers Podman via OpenTelemetry",
			"endpoints": []string{
				"/health - Health check",
				"/metrics - Métricas de containers em JSON",
				"/discovery/containers - Descoberta LLD para Zabbix",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(info)
	}
}
