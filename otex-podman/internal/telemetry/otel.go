// Copyright (c) 2026 rsdenck
// Inicialização do SDK OpenTelemetry para otex-podman
// Implementa métricas, traces e logs com exportação OTLP/gRPC para o Zabbix Proxy APM

package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploggrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	trace "go.opentelemetry.io/otel/trace"

	"otex-podman/internal/contract"
	"otex-podman/internal/config"
)

// OTELManager gerencia todos os sinais OpenTelemetry
type OTELManager struct {
	tracerProvider *sdktrace.TracerProvider
	meterProvider  *sdkmetric.MeterProvider
	loggerProvider *sdklog.LoggerProvider
	tracer         trace.Tracer
	meter          metric.Meter
	logger         sdklog.Logger
	loggerSlog     *slog.Logger
	cfg            *config.OTLPConfig
	shutdownFuncs  []func()
}

// New cria um novo gerenciador OpenTelemetry
func New(cfg *config.OTLPConfig, logger *slog.Logger) *OTELManager {
	return &OTELManager{
		cfg:        cfg,
		loggerSlog: logger,
	}
}

// Setup configura todos os sinais OpenTelemetry (traces, métricas, logs)
func (m *OTELManager) Setup(ctx context.Context) error {
	var err error

	resource := m.buildResource()

	// Configurar traces
	if m.cfg.Enabled {
		m.tracerProvider, err = sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(m.newTraceExporter(ctx)),
			sdktrace.WithResource(resource),
		)
		if err != nil {
			return fmt.Errorf("criar provedor de traces: %w", err)
		}
		otel.SetTracerProvider(m.tracerProvider)
		m.tracer = m.tracerProvider.Tracer(contract.AgentName)
		m.shutdownFuncs = append(m.shutdownFuncs, func() {
			if err := m.tracerProvider.Shutdown(ctx); err != nil {
				m.loggerSlog.Warn("erro ao desligar traces", "error", err)
			}
		})
	}

	// Configurar métricas
	if m.cfg.Enabled {
		m.meterProvider, err = sdkmetric.NewMeterProvider(
			sdkmetric.WithReader(sdkmetric.NewPeriodicReader(m.newMetricExporter(ctx),
				sdkmetric.WithInterval(time.Duration(m.cfg.MetricsIntervalSeconds)*time.Second))),
			sdkmetric.WithResource(resource),
		)
		if err != nil {
			return fmt.Errorf("criar provedor de metricas: %w", err)
		}
		otel.SetMeterProvider(m.meterProvider)
		m.meter = m.meterProvider.Meter(contract.AgentName)
		m.shutdownFuncs = append(m.shutdownFuncs, func() {
			if err := m.meterProvider.Shutdown(ctx); err != nil {
				m.loggerSlog.Warn("erro ao desligar metricas", "error", err)
			}
		})
	}

	// Configurar logs
	if m.cfg.Enabled {
		m.loggerProvider, err = sdklog.NewLoggerProvider(
			sdklog.WithProcessor(sdklog.NewBatchProcessor(m.newLogExporter(ctx))),
			sdklog.WithResource(resource),
		)
		if err != nil {
			return fmt.Errorf("criar provedor de logs: %w", err)
		}
		global.SetLoggerProvider(m.loggerProvider)
		m.logger = m.loggerProvider.Logger(contract.AgentName)
		m.shutdownFuncs = append(m.shutdownFuncs, func() {
			if err := m.loggerProvider.Shutdown(ctx); err != nil {
				m.loggerSlog.Warn("erro ao desligar logs", "error", err)
			}
		})
	}

	m.loggerSlog.Info("OpenTelemetry configurado", "endpoint", m.cfg.Endpoint, "insecure", m.cfg.Insecure)
	return nil
}

// buildResource constrói o recurso OpenTelemetry com atributos do serviço
func (m *OTELManager) buildResource() *resource.Resource {
	attrs := []attribute.KeyValue{
		attribute.String("service.name", contract.AgentName),
		attribute.String("service.version", contract.Version),
		attribute.String("telemetry.sdk.name", "opentelemetry"),
		attribute.String("telemetry.sdk.language", "go"),
		attribute.String("telemetry.sdk.version", "1.24.0"),
		attribute.String("container.runtime", "podman"),
	}

	return resource.NewWithAttributes("", attrs...)
}

// newTraceExporter cria o exportador de traces OTLP/gRPC
func (m *OTELManager) newTraceExporter(ctx context.Context) *otlptracegrpc.Exporter {
	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(m.cfg.Endpoint),
		otlptracegrpc.WithInsecure(m.cfg.Insecure),
	)
	if err != nil {
		m.loggerSlog.Warn("falha ao criar exporter de traces OTLP", "error", err)
	}
	return exporter
}

// newMetricExporter cria o exportador de métricas OTLP/gRPC
func (m *OTELManager) newMetricExporter(ctx context.Context) *otlpmetricgrpc.Exporter {
	exporter, err := otlpmetricgrpc.New(ctx,
		otlpmetricgrpc.WithEndpoint(m.cfg.Endpoint),
		otlpmetricgrpc.WithInsecure(m.cfg.Insecure),
	)
	if err != nil {
		m.loggerSlog.Warn("falha ao criar exporter de metricas OTLP", "error", err)
	}
	return exporter
}

// newLogExporter cria o exportador de logs OTLP/gRPC
func (m *OTELManager) newLogExporter(ctx context.Context) *otlploggrpc.Exporter {
	exporter, err := otlploggrpc.New(ctx,
		otlploggrpc.WithEndpoint(m.cfg.Endpoint),
		otlploggrpc.WithInsecure(m.cfg.Insecure),
	)
	if err != nil {
		m.loggerSlog.Warn("falha ao criar exporter de logs OTLP", "error", err)
	}
	return exporter
}

// Shutdown desliga todos os provedores OpenTelemetry
func (m *OTELManager) Shutdown(ctx context.Context) error {
	for i := len(m.shutdownFuncs) - 1; i >= 0; i-- {
		m.shutdownFuncs[i]()
	}
	return nil
}

// Tracer retorna o tracer configurado
func (m *OTELManager) Tracer() trace.Tracer {
	if m.tracer != nil {
		return m.tracer
	}
	return trace.NewNoopTracerProvider().Tracer("noop")
}

// Meter retorna o medidor configurado
func (m *OTELManager) Meter() metric.Meter {
	if m.meter != nil {
		return m.meter
	}
	return metric.NewNoopMeterProvider().Meter("noop")
}

// Logger retorna o logger configurado
func (m *OTELManager) Logger() sdklog.Logger {
	if m.logger != nil {
		return m.logger
	}
	return sdklog.NewNoopLoggerProvider().Logger("noop")
}

// SlogLogger retorna o logger slog para uso interno
func (m *OTELManager) SlogLogger() *slog.Logger {
	return m.loggerSlog
}
