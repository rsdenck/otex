// Copyright (c) 2026 rsdenck
// otex-podman - Agente OTEX especializado em monitoramento de containers Podman
// Parte do ecossistema ZT + OTEX para Zabbix 8.0
//
// Este agente implementa instrumentação OpenTelemetry completa para containers Podman,
// coletando métricas, logs, eventos, descoberta dinâmica e exportando via OTLP/HTTP
// para o Zabbix Proxy 8 APM.

package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"net/http"
	"time"

	"otex-podman/internal/config"
	"otex-podman/internal/exporter"
	"otex-podman/internal/health"
	"otex-podman/internal/pipeline"
	"otex-podman/internal/podman"
	"otex-podman/internal/server"
	"otex-podman/internal/telemetry"
)

var _ = http.ErrServerClosed // evitar erro de pacote nao usado em versao minima

const (
	appName    = "otex-podman"
	appVersion = "v0.1.0"
)

func main() {
	var (
		configFile = flag.String("config", "", "caminho para o arquivo de configuracao YAML")
		listen     = flag.String("listen", ":9595", "endereco para o servidor HTTP")
		version    = flag.Bool("version", false, "exibe a versao e sai")
	)
	flag.Parse()

	if *version {
		slog.Info(appName, "version", appVersion)
		os.Exit(0)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	// Carregar configuracao
	var cfg *config.Config
	var err error
	if *configFile != "" {
		cfg, err = config.Load(*configFile)
	} else {
		hostname, _ := os.Hostname()
		cfg = config.DefaultConfig(hostname, hostname)
	}
	if err != nil {
		slog.Error("falha ao carregar configuracao", "error", err)
		os.Exit(1)
	}

	slog.Info("iniciando "+appName,
		"version", appVersion,
		"host_id", cfg.HostID,
		"host_name", cfg.HostName,
		"podman_socket", cfg.Podman.SocketPath,
		"otlp_endpoint", cfg.OTLP.Endpoint,
	)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Criar cliente Podman
	podmanClient, err := podman.New(cfg.Podman.SocketPath, logger)
	if err != nil {
		slog.Error("falha ao criar cliente Podman", "error", err)
		os.Exit(1)
	}

	// Verificar saude do Podman
	if err := podmanClient.Health(ctx); err != nil {
		slog.Warn("socket do Podman nao esta acessivel", "error", err)
	}

	// Criar gerenciador OpenTelemetry
	otelMgr := telemetry.New(&cfg.OTLP, logger)
	if err := otelMgr.Setup(ctx); err != nil {
		slog.Warn("falha ao configurar OpenTelemetry, continuando sem OTLP", "error", err)
	}
	defer otelMgr.Shutdown(ctx)

	// Criar exporter
	exp, err := exporter.New(cfg, logger)
	if err != nil {
		slog.Error("falha ao criar exporter", "error", err)
		os.Exit(1)
	}

	// Criar health manager
	h := health.New(podmanClient, logger)
	h.Register("podman_socket", func(ctx context.Context) error {
		return podmanClient.Health(ctx)
	})
	h.Register("otel", func(ctx context.Context) error {
		return nil // OTLP nao tem health check sincronico simples
	})

	// Criar servidor HTTP
	srv := server.New(*listen, h, podmanClient, logger)

	// Criar pipeline
	p := pipeline.New(exp, logger)

	// Iniciar servidor HTTP em background
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("erro no servidor HTTP", "error", err)
			os.Exit(1)
		}
	}()

	// Iniciar pipeline de telemetria em background
	go func() {
		if err := p.Run(ctx); err != nil && err != context.Canceled {
			slog.Error("pipeline encerrou com erro", "error", err)
		}
	}()

	// Aguardar sinal de desligamento
	<-ctx.Done()
	slog.Info("desligando " + appName + "...")

	// Desligar servidor HTTP
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("erro ao desligar servidor HTTP", "error", err)
	}

	// Parar pipeline
	if err := p.Stop(ctx); err != nil {
		slog.Error("erro ao parar pipeline", "error", err)
	}

	slog.Info(appName + " desligado com sucesso")
}
