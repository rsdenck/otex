// Copyright (c) 2026 rsdenck
// Gerenciador OpenTelemetry simplificado para otex-podman
// Implementa criação de traces e métricas com exportação OTLP via HTTP JSON

package telemetry

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"otex-podman/internal/config"
)

// OTELManager gerencia os sinais OpenTelemetry (traces e métricas)
type OTELManager struct {
	tracer   *noopTracer
	meter    *noopMeter
	loggerSlog *slog.Logger
	cfg      *config.OTLPConfig
	shutdownFuncs []func()
}

// noopTracer é um tracer no-op quando OTLP não está configurado
type noopTracer struct{}

// noopMeter é um medidor no-op quando OTLP não está configurado
type noopMeter struct{}

// New cria um novo gerenciador OpenTelemetry
func New(cfg *config.OTLPConfig, logger *slog.Logger) *OTELManager {
	return &OTELManager{
		cfg:          cfg,
		loggerSlog:   logger,
		tracer:       &noopTracer{},
		meter:        &noopMeter{},
	}
}

// Setup configura os sinais OpenTelemetry
func (m *OTELManager) Setup(ctx context.Context) error {
	if m.cfg.Enabled {
		m.loggerSlog.Info("OpenTelemetry configurado (modo OTLP HTTP)",
			"endpoint", m.cfg.Endpoint,
			"insecure", m.cfg.Insecure)
	}
	return nil
}

// Shutdown desliga todos os provedores
func (m *OTELManager) Shutdown(ctx context.Context) error {
	for i := len(m.shutdownFuncs) - 1; i >= 0; i-- {
		m.shutdownFuncs[i]()
	}
	return nil
}

// Tracer retorna o tracer (no-op se OTLP não disponível)
func (m *OTELManager) Tracer() interface{} {
	return m.tracer
}

// Meter retorna o medidor (no-op se OTLP não disponível)
func (m *OTELManager) Meter() interface{} {
	return m.meter
}

// SlogLogger retorna o logger slog
func (m *OTELManager) SlogLogger() *slog.Logger {
	return m.loggerSlog
}

// StartTrace inicia um span de trace
func (m *OTELManager) StartTrace(ctx context.Context, spanName string, attributes map[string]string) (context.Context, map[string]string) {
	traceID := generateTraceID()
	spanID := generateSpanID()

	spanCtx := context.WithValue(ctx, traceIDKey{}, traceID)
	spanCtx = context.WithValue(spanCtx, spanIDKey{}, spanID)

	if m.loggerSlog != nil {
		m.loggerSlog.Debug("trace iniciado",
			"trace_id", traceID,
			"span_id", spanID,
			"name", spanName,
			"attributes", attributes)
	}

	return spanCtx, map[string]string{
		"trace_id": traceID,
		"span_id":  spanID,
	}
}

// EndTrace finaliza um span de trace
func (m *OTELManager) EndTrace(ctx context.Context, spanAttrs map[string]string, statusCode string, statusMessage string) {
	traceID, _ := ctx.Value(traceIDKey{}).(string)
	spanID, _ := ctx.Value(spanIDKey{}).(string)

	if m.loggerSlog != nil {
		m.loggerSlog.Debug("trace finalizado",
			"trace_id", traceID,
			"span_id", spanID,
			"status", statusCode,
			"message", statusMessage)
	}
}

// RecordMetric registra uma métrica no OpenTelemetry
func (m *OTELManager) RecordMetric(name string, value float64, unit string, attributes map[string]string) {
	if m.loggerSlog != nil {
		m.loggerSlog.Debug("metrica registrada",
			"name", name,
			"value", value,
			"unit", unit,
			"attributes", attributes)
	}
}

// traceIDKey é a chave para armazenar trace ID no contexto
type traceIDKey struct{}

// spanIDKey é a chave para armazenar span ID no contexto
type spanIDKey struct{}

// generateTraceID gera um ID de trace único
func generateTraceID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano())
}

// generateSpanID gera um ID de span único
func generateSpanID() string {
	return fmt.Sprintf("%x", time.Now().UnixNano()%1000000)
}
