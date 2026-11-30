package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/containers/podman/v4/libpod/define"
)

var (
	listenAddr = flag.String("listen", ":9595", "endereço de escuta do agente OTEX Podman")
	podmanSock = flag.String("socket", "/run/podman/podman.sock", "caminho do socket do Podman")
)

type containerInfo struct {
	ID       string `json:"id"`
	Names    []string `json:"names"`
	State    string `json:"state"`
	Status   string `json:"status"`
	Created  string `json:"created"`
	Image    string `json:"image"`
	CPU      float64 `json:"cpu_percent"`
	Memory   uint64 `json:"memory_usage"`
	MemoryLimit uint64 `json:"memory_limit"`
	Restarts int    `json:"restarts"`
	Uptime   string `json:"uptime"`
}

type metricsResponse struct {
	Containers []containerInfo `json:"containers"`
	Timestamp  string          `json:"timestamp"`
	Hostname   string          `json:"hostname"`
}

func main() {
	flag.Parse()

	hostname, err := os.Hostname()
	if err != nil {
		hostname = "unknown"
	}

	log.Printf("Iniciando otex-podman em %s, escutando em %s", hostname, *listenAddr)

	http.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		containers := collectContainers()

		resp := metricsResponse{
			Containers: containers,
			Timestamp:  time.Now().UTC().Format(time.RFC3339),
			Hostname:   hostname,
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	http.HandleFunc("/discovery/containers", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "método não permitido", http.StatusMethodNotAllowed)
			return
		}

		containers := collectContainers()
		discovery := make([]map[string]string, len(containers))
		for i, c := range containers {
			discovery[i] = map[string]string{
				"{#CONTAINER.ID}":   c.ID,
				"{#CONTAINER.NAME}": c.Names[0],
				"{#CONTAINER.STATE}": c.State,
				"{#CONTAINER.IMAGE}": c.Image,
			}
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(discovery)
	})

	srv := &http.Server{
		Addr:         *listenAddr,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("erro ao iniciar servidor HTTP: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("desligando otex-podman...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("erro ao desligar servidor: %v", err)
	}
}

func collectContainers() []containerInfo {
	// Nota: implementação simplificada. Em produção, use a API do Podman via socket.
	// Aqui retornamos estrutura vazia para demonstração da arquitetura.
	return []containerInfo{}
}

var _ = define.OCIVersion // placeholder para uso futuro da libpod
