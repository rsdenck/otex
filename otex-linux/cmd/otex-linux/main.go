// Command otex-linux collects RHEL/Linux telemetry through the OTEX
// contract and exports it via independent Go-native adapters.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rsdenck/otex/otex-linux/internal/collector"
	"github.com/rsdenck/otex/otex-linux/internal/config"
	"github.com/rsdenck/otex/otex-linux/internal/contract"
	"github.com/rsdenck/otex/otex-linux/internal/exporter"
)

var (
	configPath  = flag.String("config", os.Getenv("OTEX_LINUX_CONFIG"), "path to JSON configuration file")
	once        = flag.Bool("once", false, "collect and export a single batch, then exit")
	showVersion = flag.Bool("version", false, "print module and contract versions")
)

func main() {
	flag.Parse()
	if *showVersion {
		fmt.Printf("otex-linux %s contract %s\n", contract.ModuleVersion, contract.ContractVersion)
		return
	}
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration error:", err)
		os.Exit(2)
	}
	logger := newLogger(cfg.LogLevel)
	logger.Info("otex-linux starting",
		"module_version", contract.ModuleVersion,
		"contract_version", contract.ContractVersion,
		"host", cfg.HostName, "interval", cfg.Interval.String())

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	coll := collector.New(cfg, logger)
	adapters, err := exporter.Build(cfg.Exporters, logger)
	if err != nil {
		logger.Error("failed to initialise exporters", "error", err.Error())
		os.Exit(1)
	}
	defer func() {
		if err := exporter.CloseAll(adapters); err != nil {
			logger.Warn("exporter shutdown reported errors", "error", err.Error())
		}
	}()
	if len(adapters) == 0 {
		logger.Warn("no exporters enabled: telemetry will only be collected and validated")
	}
	if err := exporter.StartAll(ctx, adapters); err != nil {
		logger.Error("failed to start exporters", "error", err.Error())
		os.Exit(1)
	}
	if err := runCycle(ctx, coll, adapters, logger); err != nil {
		logger.Error("collection cycle failed", "error", err.Error())
		if *once {
			os.Exit(1)
		}
	}
	if *once {
		return
	}

	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			logger.Info("otex-linux stopping")
			return
		case <-ticker.C:
			if err := runCycle(ctx, coll, adapters, logger); err != nil {
				logger.Error("collection cycle failed", "error", err.Error())
			}
		}
	}
}

func runCycle(ctx context.Context, coll *collector.Collector, adapters []exporter.Exporter, logger *slog.Logger) error {
	batch, err := coll.Collect(ctx)
	if err != nil {
		return fmt.Errorf("collect batch: %w", err)
	}
	for _, adapter := range adapters {
		if err := adapter.Export(ctx, &batch); err != nil {
			logger.Error("export failed", "exporter", adapter.Name(), "error", err.Error())
			continue
		}
		logger.Debug("export completed", "exporter", adapter.Name(), "observations", len(batch.Observations))
	}
	return nil
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slogLevel}))
}
