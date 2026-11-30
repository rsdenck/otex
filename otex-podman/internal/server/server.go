// Copyright (c) 2026 rsdenck
// Servidor HTTP do otex-podman
// Expõe endpoints para o Zabbix HTTP Agent consumir telemetria de containers Podman

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"otex-podman/internal/collector"
	"otex-podman/internal/discovery"
	"otex-podman/internal/exporter"
)

// Server é o servidor HTTP do otex-podman
type Server struct {
	listenAddr  string
	coll        *collector.Collector
	disc        *discovery.Discovery
	exp         exporter.Exporter
	httpServer  *http.Server
}

// New cria um novo servidor HTTP
func New(listenAddr string, coll *collector.Collector, disc *discovery.Discovery, exp exporter.Exporter) *Server {
	mux := http.NewServeMux()

	// Endpoint de métricas para o Zabbix HTTP Agent
	mux.HandleFunc("/metrics", handleMetrics(coll))

	// Endpoint de health check
	mux.HandleFunc("/health", handleHealth(coll))

	// Endpoint de discovery para LLD do Zabbix
	mux.HandleFunc("/discovery/containers", disc.Handler())

	// Endpoint de informações do agente
	mux.HandleFunc("/", handleInfo())

	return &Server{
		listenAddr: listenAddr,
		coll:       coll,
		disc:       disc,
		exp:        exp,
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
	log.Printf("Servidor HTTP escutando em %s", s.listenAddr)
	return s.httpServer.ListenAndServe()
}

// Shutdown desliga o servidor HTTP graciosamente
func (s *Server) Shutdown(ctx context.Context) error {
	return s.httpServer.Shutdown(ctx)
}

// handleMetrics retorna todas as métricas em formato JSON para o Zabbix
func handleMetrics(coll *collector.Collector) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
		defer cancel()

		collection, err := coll.Collect(ctx)
		if err != nil {
			log.Printf("Erro ao coletar métricas: %v", err)
			http.Error(w, "erro ao coletar métricas", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(collection)
	}
}

// handleHealth retorna o status de saúde do agente
func handleHealth(coll *collector.Collector) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()

		if err := coll.Health(ctx); err != nil {
			log.Printf("Health check falhou: %v", err)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusServiceUnavailable)
			json.NewEncoder(w).Encode(map[string]string{"status": "unhealthy", "error": err.Error()})
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}
}

// handleInfo retorna informações sobre o agente
func handleInfo() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		info := map[string]interface{}{
			"name":    "otex-podman",
			"version": "v0.1.0",
			"description": "Agente OTEX para monitoramento de containers Podman",
			"endpoints": []string{
				"/metrics - Métricas de containers em JSON",
				"/health - Health check",
				"/discovery/containers - Descoberta LLD para Zabbix",
			},
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(info)
	}
}

// fmt é usado para evitar erro de importação não utilizada
var _ = fmt.Sprintf
