// Copyright (c) 2026 rsdenck
// otex-podman - Agente OTEX especializado em monitoramento de containers Podman
// Parte do ecossistema ZT + OTEX para Zabbix 8.0
//
// Este agente implementa instrumentação real de containers Podman,
// coletando métricas, descoberta dinâmica e telemetria para o Zabbix 8 APM.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"otex-podman/internal/collector"
	"otex-podman/internal/discovery"
	"otex-podman/internal/exporter"
	"otex-podman/internal/server"
)

const (
	appName    = "otex-podman"
	appVersion = "v0.1.0"
)

var (
	listenAddr    = flag.String("listen", ":9595", "Endereço de escuta do servidor HTTP")
	podmanSocket  = flag.String("socket", "/run/podman/podman.sock", "Caminho do socket do Podman")
	clickhouseURL = flag.String("clickhouse-url", "", "URL do ClickHouse para exportação de telemetria (opcional)")
	clickhouseDB  = flag.String("clickhouse-db", "zabbix", "Banco de dados ClickHouse")
	clickhouseUser = flag.String("clickhouse-user", "zabbix", "Usuário ClickHouse")
	clickhousePass = flag.String("clickhouse-pass", "", "Senha ClickHouse")
	zabbixURL     = flag.String("zabbix-url", "", "URL do Zabbix Server/Proxy para envio via HTTP Agent")
	zabbixToken   = flag.String("zabbix-token", "", "Token de API do Zabbix")
	collectionInterval = flag.Duration("interval", 30*time.Second, "Intervalo de coleta de métricas")
)

func main() {
	flag.Parse()

	log.Printf("Iniciando %s versão %s", appName, appVersion)
	log.Printf("Socket do Podman: %s", *podmanSocket)
	log.Printf("Escutando em: %s", *listenAddr)
	log.Printf("Intervalo de coleta: %s", *collectionInterval)

	// Validar se o socket do Podman existe
	if _, err := os.Stat(*podmanSocket); os.IsNotExist(err) {
		log.Fatalf("Socket do Podman não encontrado: %s", *podmanSocket)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Inicializar coletor de métricas do Podman
	coll, err := collector.New(ctx, *podmanSocket)
	if err != nil {
		log.Fatalf("Erro ao inicializar coletor do Podman: %v", err)
	}

	// Inicializar descobridor de containers
	disc := discovery.New(ctx, coll)

	// Inicializar exportador (ClickHouse / Zabbix)
	var exp exporter.Exporter
	if *clickhouseURL != "" {
		exp = exporter.NewClickHouse(*clickhouseURL, *clickhouseDB, *clickhouseUser, *clickhousePass)
		log.Printf("Exportação para ClickHouse ativada: %s", *clickhouseURL)
	} else {
		exp = exporter.NewNop()
		log.Println("Exportação para ClickHouse desativada (sem --clickhouse-url)")
	}

	// Inicializar servidor HTTP
	srv := server.New(*listenAddr, coll, disc, exp)

	// Iniciar coleta periódica em background
	go collectionLoop(ctx, coll, exp, *collectionInterval)

	// Iniciar servidor HTTP
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Erro no servidor HTTP: %v", err)
		}
	}()

	// Aguardar sinal de desligamento
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Desligando otex-podman...")

	cancel()

	// Desligar servidor HTTP com timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Erro ao desligar servidor HTTP: %v", err)
	}

	log.Println("otex-podman desligado com sucesso")
}

func collectionLoop(ctx context.Context, coll *collector.Collector, exp exporter.Exporter, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Primeira coleta imediata
	collectAndExport(ctx, coll, exp)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			collectAndExport(ctx, coll, exp)
		}
	}
}

func collectAndExport(ctx context.Context, coll *collector.Collector, exp exporter.Exporter) {
	metrics, err := coll.Collect(ctx)
	if err != nil {
		log.Printf("Erro na coleta de métricas: %v", err)
		return
	}

	log.Printf("Coletadas %d métricas de %d containers",
		len(metrics.Metrics), len(metrics.Containers))

	if err := exp.Export(ctx, metrics); err != nil {
		log.Printf("Erro na exportação de telemetria: %v", err)
	}
}
