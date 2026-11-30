package exporter

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

var prometheusInvalid = regexp.MustCompile(`[^a-zA-Z0-9_]`)

// PrometheusExporter exposes the last collected batch in Prometheus text
// format. String metrics are emitted as *_info gauges with a value label.
type PrometheusExporter struct {
	cfg    config.PrometheusConfig
	logger *slog.Logger

	mu       sync.RWMutex
	current  contract.Batch
	server   *http.Server
	started  bool
	shutdown chan struct{}
}

// NewPrometheus creates a Prometheus exporter.
func NewPrometheus(cfg config.PrometheusConfig, logger *slog.Logger) *PrometheusExporter {
	if logger == nil {
		logger = slog.Default()
	}
	if cfg.Path == "" {
		cfg.Path = "/metrics"
	}
	return &PrometheusExporter{cfg: cfg, logger: logger}
}

func (e *PrometheusExporter) Name() string { return "prometheus" }

// Start launches the HTTP endpoint. It returns immediately.
func (e *PrometheusExporter) Start(ctx context.Context) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.started {
		return nil
	}
	mux := http.NewServeMux()
	mux.HandleFunc(e.cfg.Path, e.handler)
	e.server = &http.Server{
		Addr:              e.cfg.Listen,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	e.started = true
	e.shutdown = make(chan struct{})
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := e.server.Shutdown(shutdownCtx); err != nil {
			e.logger.Warn("prometheus shutdown failed", "error", err.Error())
		}
		close(e.shutdown)
	}()
	go func() {
		e.logger.Info("prometheus exporter listening", "address", e.cfg.Listen, "path", e.cfg.Path)
		if err := e.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			e.logger.Error("prometheus exporter stopped", "error", err.Error())
		}
	}()
	return nil
}

func (e *PrometheusExporter) handler(w http.ResponseWriter, _ *http.Request) {
	e.mu.RLock()
	batch := e.current
	e.mu.RUnlock()
	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_, _ = w.Write(RenderPrometheus(batch))
}

func (e *PrometheusExporter) Export(_ context.Context, batch contract.Batch) error {
	e.mu.Lock()
	e.current = batch
	e.mu.Unlock()
	return nil
}

func (e *PrometheusExporter) Close() error {
	e.mu.Lock()
	server := e.server
	shutdown := e.shutdown
	e.mu.Unlock()
	if server == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	err := server.Shutdown(ctx)
	if shutdown != nil {
		<-shutdown
	}
	return err
}

// RenderPrometheus converts a batch to Prometheus text exposition.
func RenderPrometheus(batch contract.Batch) []byte {
	var out strings.Builder
	declaredTypes := map[string]bool{}
	for _, obs := range batch.SortedObservations() {
		for _, name := range SortedMetricNames(obs) {
			metric := obs.Metrics[name]
			base := prometheusInvalid.ReplaceAllString("podman_"+obs.Entity+"_"+name, "_")
			labels := prometheusLabels(obs)
			if value, ok := contract.Float(metric.Value); ok {
				if !declaredTypes[base] {
					declaredTypes[base] = true
					out.WriteString("# TYPE " + base + " gauge\n")
				}
				out.WriteString(base + labels + " " + contract.String(value) + "\n")
				continue
			}
			infoName := base + "_info"
			if !declaredTypes[infoName] {
				declaredTypes[infoName] = true
				out.WriteString("# TYPE " + infoName + " gauge\n")
			}
			infoLabels := appendLabel(labels, "value", contract.String(metric.Value))
			out.WriteString(infoName + infoLabels + " 1\n")
		}
	}
	return []byte(out.String())
}

func prometheusLabels(obs contract.Observation) string {
	labels := map[string]string{
		"entity": obs.Entity,
		"id":     obs.ID,
	}
	if obs.Name != "" {
		labels["name"] = obs.Name
	}
	for key, value := range obs.Labels {
		labels[key] = value
	}
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteByte('{')
	for i, key := range keys {
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteString(prometheusInvalid.ReplaceAllString(key, "_"))
		out.WriteString("=\"")
		out.WriteString(strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n").Replace(labels[key]))
		out.WriteByte('"')
	}
	out.WriteByte('}')
	return out.String()
}

func appendLabel(labels, key, value string) string {
	safeKey := prometheusInvalid.ReplaceAllString(key, "_")
	escaped := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n").Replace(value)
	if labels == "" || labels == "{}" {
		return "{" + safeKey + "=\"" + escaped + "\"}"
	}
	return strings.TrimSuffix(labels, "}") + "," + safeKey + "=\"" + escaped + "\"}"
}
