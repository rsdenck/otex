// Copyright (c) 2026 rsdenck
// Exporter principal - orquestra coleta e exportação de telemetria

package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"otex-podman/internal/collector"
	"otex-podman/internal/config"
	"otex-podman/internal/contract"
	"otex-podman/internal/podman"
	"otex-podman/internal/discovery"
	"otex-podman/internal/telemetry"
)

// Exporter orquestra a coleta e exportação de telemetria
type Exporter struct {
	cfg      *config.Config
	logger   *slog.Logger
	client   *podman.Client
	otel     *telemetry.OTELManager
	otlp     *OTLPExporter
	metrics  *collector.MetricsCollector
	logs     *collector.LogsCollector
	events   *collector.EventsCollector
	network  *collector.NetworkCollector
	resource *collector.ResourceCollector
	disc     *discovery.Discovery
	running  bool
}

// New cria um novo exporter
func New(cfg *config.Config, logger *slog.Logger) (*Exporter, error) {
	client, err := podman.New(cfg.Podman.SocketPath, logger)
	if err != nil {
		return nil, fmt.Errorf("criar cliente Podman: %w", err)
	}

	otelMgr := telemetry.New(&cfg.OTLP, logger)
	if err := otelMgr.Setup(context.Background()); err != nil {
		logger.Warn("falha ao configurar OpenTelemetry, continuando sem OTLP", "error", err)
	}

	return &Exporter{
		cfg:      cfg,
		logger:   logger,
		client:   client,
		otel:     otelMgr,
		otlp:     NewOTLP(&cfg.OTLP, logger),
		metrics:  collector.NewMetrics(client, logger),
		logs:     collector.NewLogs(client, logger),
		events:   collector.NewEvents(client, logger),
		network:  collector.NewNetwork(client, logger),
		resource: collector.NewResource(logger),
		disc:     discovery.New(client, logger, &cfg.Discovery, cfg.HostID, cfg.HostName),
	}, nil
}

// Start inicia o loop de coleta e exportação
func (e *Exporter) Start(ctx context.Context) error {
	e.running = true
	defer func() { e.running = false }()

	// Descoberta inicial
	if err := e.discover(ctx); err != nil {
		e.logger.Warn("descoberta inicial falhou", "error", err)
	}

	// Tickers para coleta periódica
	metricsTicker := time.NewTicker(time.Duration(e.cfg.Metrics.IntervalSeconds) * time.Second)
	logsTicker := time.NewTicker(time.Duration(e.cfg.Logs.IntervalSeconds) * time.Second)
	eventsTicker := time.NewTicker(time.Duration(e.cfg.Events.IntervalSeconds) * time.Second)
	networkTicker := time.NewTicker(time.Duration(e.cfg.Network.IntervalSeconds) * time.Second)
	resourceTicker := time.NewTicker(time.Duration(e.cfg.Resource.IntervalSeconds) * time.Second)
	discoveryTicker := time.NewTicker(time.Duration(e.cfg.Discovery.IntervalSeconds) * time.Second)

	defer metricsTicker.Stop()
	defer logsTicker.Stop()
	defer eventsTicker.Stop()
	defer networkTicker.Stop()
	defer resourceTicker.Stop()
	defer discoveryTicker.Stop()

	// Coleta inicial
	if err := e.collectAndExport(ctx); err != nil {
		e.logger.Warn("coleta inicial falhou", "error", err)
	}

	for {
		select {
		case <-ctx.Done():
			e.logger.Info("contexto cancelado, encerrando exporter")
			return nil
		case <-metricsTicker.C:
			if err := e.collectMetrics(ctx); err != nil {
				e.logger.Warn("coleta de metricas falhou", "error", err)
			}
		case <-logsTicker.C:
			if err := e.collectLogs(ctx); err != nil {
				e.logger.Warn("coleta de logs falhou", "error", err)
			}
		case <-eventsTicker.C:
			if err := e.collectEvents(ctx); err != nil {
				e.logger.Warn("coleta de eventos falhou", "error", err)
			}
		case <-networkTicker.C:
			if err := e.collectNetwork(ctx); err != nil {
				e.logger.Warn("coleta de rede falhou", "error", err)
			}
		case <-resourceTicker.C:
			if err := e.collectResource(ctx); err != nil {
				e.logger.Warn("coleta de recursos falhou", "error", err)
			}
		case <-discoveryTicker.C:
			if err := e.discover(ctx); err != nil {
				e.logger.Warn("descoberta falhou", "error", err)
			}
		}
	}
}

// collectAndExport executa coleta completa e exportação
func (e *Exporter) collectAndExport(ctx context.Context) error {
	containers, err := e.client.ListContainers(ctx)
	if err != nil {
		return fmt.Errorf("listar containers: %w", err)
	}

	for _, container := range containers {
		containerName := container.CleanName()
		if e.shouldSkipContainer(containerName) {
			continue
		}

		// Coletar métricas
		if e.cfg.Metrics.Enabled {
			batch, err := e.metrics.Collect(ctx, container.ID, containerName)
			if err != nil {
				e.logger.Warn("falha ao coletar metricas", "container", containerName, "error", err)
				continue
			}
			if err := e.otlp.Export(ctx, batch); err != nil {
				e.logger.Warn("falha ao exportar metricas", "container", containerName, "error", err)
			}
		}
	}

	return nil
}

// collectMetrics coleta métricas de todos os containers
func (e *Exporter) collectMetrics(ctx context.Context) error {
	containers, err := e.client.ListContainers(ctx)
	if err != nil {
		return fmt.Errorf("listar containers: %w", err)
	}

	for _, container := range containers {
		containerName := container.CleanName()
		if e.shouldSkipContainer(containerName) {
			continue
		}

		batch, err := e.metrics.Collect(ctx, container.ID, containerName)
		if err != nil {
			e.logger.Debug("falha ao coletar metricas", "container", containerName, "error", err)
			continue
		}
		if err := e.otlp.Export(ctx, batch); err != nil {
			e.logger.Warn("falha ao exportar metricas", "container", containerName, "error", err)
		}
	}

	return nil
}

// collectLogs coleta logs de todos os containers
func (e *Exporter) collectLogs(ctx context.Context) error {
	if !e.cfg.Logs.Enabled {
		return nil
	}

	containers, err := e.client.ListContainers(ctx)
	if err != nil {
		return fmt.Errorf("listar containers: %w", err)
	}

	for _, container := range containers {
		containerName := container.CleanName()
		if e.shouldSkipContainer(containerName) {
			continue
		}

		batch, err := e.logs.Collect(ctx, container.ID, containerName, e.cfg.Logs.Since)
		if err != nil {
			e.logger.Debug("falha ao coletar logs", "container", containerName, "error", err)
			continue
		}
		if err := e.otlp.Export(ctx, batch); err != nil {
			e.logger.Warn("falha ao exportar logs", "container", containerName, "error", err)
		}
	}

	return nil
}

// collectEvents coleta eventos do Podman
func (e *Exporter) collectEvents(ctx context.Context) error {
	if !e.cfg.Events.Enabled {
		return nil
	}

	batch, err := e.events.Collect(ctx, e.cfg.HostID, e.cfg.HostName)
	if err != nil {
		return fmt.Errorf("coletar eventos: %w", err)
	}
	if err := e.otlp.Export(ctx, batch); err != nil {
		e.logger.Warn("falha ao exportar eventos", "error", err)
	}

	return nil
}

// collectNetwork coleta informações de rede
func (e *Exporter) collectNetwork(ctx context.Context) error {
	if !e.cfg.Network.Enabled {
		return nil
	}

	batch, err := e.network.Collect(ctx, e.cfg.HostID, e.cfg.HostName)
	if err != nil {
		return fmt.Errorf("coletar rede: %w", err)
	}
	if err := e.otlp.Export(ctx, batch); err != nil {
		e.logger.Warn("falha ao exportar rede", "error", err)
	}

	return nil
}

// collectResource coleta informações de recursos
func (e *Exporter) collectResource(ctx context.Context) error {
	if !e.cfg.Resource.Enabled {
		return nil
	}

	containers, err := e.client.ListContainers(ctx)
	if err != nil {
		return fmt.Errorf("listar containers: %w", err)
	}

	for _, container := range containers {
		containerName := container.CleanName()
		if e.shouldSkipContainer(containerName) {
			continue
		}

		batch, err := e.resource.Collect(ctx, container.ID, containerName)
		if err != nil {
			e.logger.Debug("falha ao coletar recursos", "container", containerName, "error", err)
			continue
		}
		if err := e.otlp.Export(ctx, batch); err != nil {
			e.logger.Warn("falha ao exportar recursos", "container", containerName, "error", err)
		}
	}

	return nil
}

// discover executa descoberta dinâmica
func (e *Exporter) discover(ctx context.Context) error {
	batch, err := e.disc.Discover(ctx, e.cfg.HostID, e.cfg.HostName)
	if err != nil {
		return fmt.Errorf("descoberta: %w", err)
	}
	if err := e.otlp.Export(ctx, batch); err != nil {
		e.logger.Warn("falha ao exportar descoberta", "error", err)
	}
	return nil
}

// shouldSkipContainer verifica se um container deve ser ignorado com base nos filtros
func (e *Exporter) shouldSkipContainer(containerName string) bool {
	// Verificar exclusões
	for _, exclude := range e.cfg.Metrics.Containers.Exclude {
		if containerName == exclude {
			return true
		}
	}
	// Se há filtros de nomes definidos, verificar inclusão
	if len(e.cfg.Metrics.Containers.Names) > 0 {
		found := false
		for _, name := range e.cfg.Metrics.Containers.Names {
			if containerName == name {
				found = true
				break
			}
		}
		if !found {
			return true
		}
	}
	return false
}

// IsRunning retorna se o exporter está em execução
func (e *Exporter) IsRunning() bool {
	return e.running
}

// Shutdown desliga o exporter
func (e *Exporter) Shutdown(ctx context.Context) error {
	if e.otel != nil {
		return e.otel.Shutdown(ctx)
	}
	return nil
}

// CleanName retorna o nome do container sem a barra inicial
func (c podman.Container) CleanName() string {
	if len(c.Names) == 0 {
		return "unknown"
	}
	name := c.Names[0]
	if len(name) > 0 && name[0] == '/' {
		name = name[1:]
	}
	return name
}
