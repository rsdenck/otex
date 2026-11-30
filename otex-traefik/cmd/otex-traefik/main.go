package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/rsdenck/otex/otex-traefik/internal/config"
	"github.com/rsdenck/otex/otex-traefik/internal/exporter"
	"github.com/rsdenck/otex/sdk/go/contract"
)

func main() {
	var (
		configFile = flag.String("config", "", "caminho para o arquivo de configuracao")
		listen     = flag.String("listen", ":9190", "endereco para o servidor de metricas")
		version    = flag.Bool("version", false, "exibe a versao e sai")
	)
	flag.Parse()

	if *version {
		slog.Info("otex-traefik", "version", contract.Version())
		os.Exit(0)
	}

	cfg, err := config.Load(*configFile)
	if err != nil {
		slog.Error("falha ao carregar configuracao", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	exp, err := exporter.New(cfg, logger)
	if err != nil {
		slog.Error("falha ao criar exporter", "error", err)
		os.Exit(1)
	}

	if err := exp.Start(ctx); err != nil {
		slog.Error("exporter encerrou com erro", "error", err)
		os.Exit(1)
	}

	slog.Info("otex-traefik finalizado")
}
