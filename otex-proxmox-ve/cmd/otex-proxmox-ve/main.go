// Command otex-proxmox-ve collects Proxmox VE telemetry through the OTEX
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

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/collector"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/config"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/contract"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/exporter"
)

var (
	configPath  = flag.String("config", os.Getenv("OTEX_PROXMOX_VE_CONFIG"), "path to JSON configuration file")
	once        = flag.Bool("once", false, "collect and export a single batch, then exit")
	showVersion = flag.Bool("version", false, "print module and contract versions")
)

func main() {
	flag.Parse()
	if *showVersion {
		fmt.Printf("otex-proxmox-ve %s contract %s\n", contract.ModuleVersion, contract.ContractVersion)
		return
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "configuration error:", err)
		os.Exit(2)
	}

	logger := newLogger(cfg.LogLevel)
	logger.Info("otex-proxmox-ve starting",
		"module_version", contract.ModuleVersion,
		"contract_version", contract.ContractVersion,
		"endpoint", cfg.Endpoint,
		"interval", cfg.Interval.String(),
	)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	api, err := client.New(cfg, logger)
	if err != nil {
		logger.Error("failed to initialise Proxmox VE client", "error", err.Error())
		os.Exit(1)
	}
	defer api.Close()

	coll := collector.New(cfg, api, logger)
	exporters, err := exporter.Build(cfg, logger)
	if err != nil {
		logger.Error("failed to initialise exporters", "error", err.Error())
		os.Exit(1)
	}
	defer func() {
		if err := exporter.CloseAll(exporters); err != nil {
			logger.Warn("exporter shutdown reported errors", "error", err.Error())
		}
	}()
	if len(exporters) == 0 {
		logger.Warn("no exporters enabled: telemetry will only be collected and validated")
	}
	if err := exporter.StartAll(ctx, exporters); err != nil {
		logger.Error("failed to start exporters", "error", err.Error())
		os.Exit(1)
	}

	if err := runCycle(ctx, coll, exporters, logger); err != nil {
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
			logger.Info("otex-proxmox-ve stopping")
			return
		case <-ticker.C:
			if err := runCycle(ctx, coll, exporters, logger); err != nil {
				logger.Error("collection cycle failed", "error", err.Error())
			}
		}
	}
}

func runCycle(ctx context.Context, coll *collector.Collector, exporters []exporter.Exporter, logger *slog.Logger) error {
	batch, err := coll.Collect(ctx)
	if err != nil {
		return fmt.Errorf("collect batch: %w", err)
	}
	for _, ex := range exporters {
		if err := ex.Export(ctx, &batch); err != nil {
			logger.Error("export failed", "exporter", ex.Name(), "error", err.Error())
			continue
		}
		logger.Debug("export completed", "exporter", ex.Name(), "observations", len(batch.Observations))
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
	handler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slogLevel})
	return slog.New(handler)
}
