package exporter

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rsdenck/otex/sdk/go/config"
	"github.com/rsdenck/otex/sdk/go/contract"
)

type promSample struct {
	labels map[string]string
	value  float64
}

// PrometheusExporter keeps the latest observations in memory and serves them
// in Prometheus text format. Logs and traces are ignored by this adapter.
type PrometheusExporter struct {
	cfg    config.PrometheusConfig
	logger *slog.Logger
	mu     sync.RWMutex
	latest map[string]promSample
	server *http.Server
}

// NewPrometheus creates a pull-based Prometheus exporter.
func NewPrometheus(cfg config.PrometheusConfig, logger *slog.Logger) *PrometheusExporter {
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1:9090"
	}
	if cfg.Path == "" {
		cfg.Path = "/metrics"
	}
	if logger == nil {
		logger = slog.Default()
	}
	return &PrometheusExporter{cfg: cfg, logger: logger, latest: map[string]promSample{}}
}

func (e *PrometheusExporter) Name() string { return "prometheus" }

// Start binds the listener immediately so configuration errors are visible.
func (e *PrometheusExporter) Start(ctx context.Context) error {
	listener, err := net.Listen("tcp", e.cfg.Listen)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", e.cfg.Listen, err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc(e.cfg.Path, e.handle)
	e.server = &http.Server{Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	go func() {
		if err := e.server.Serve(listener); err != nil && err != http.ErrServerClosed {
			e.logger.Error("prometheus server stopped", "error", err.Error())
		}
	}()
	e.logger.Info("prometheus exporter listening", "listen", e.cfg.Listen, "path", e.cfg.Path)
	return nil
}

func (e *PrometheusExporter) Export(ctx context.Context, signal any) error {
	batch, ok := signal.(*contract.Batch)
	if !ok || batch == nil {
		return nil
	}
	snapshot := make(map[string]promSample)
	for _, obs := range batch.SortedObservations() {
		for name, metric := range obs.Metrics {
			value, ok := contract.Float(metric.Value)
			if !ok {
				continue
			}
			labels := map[string]string{
				"source": batch.Source,
				"entity": obs.Entity,
				"id":     obs.ID,
			}
			for key, label := range obs.Labels {
				labels[key] = label
			}
			key := prometheusName(name, metric.Unit) + "\x00" + stableLabels(labels)
			snapshot[key] = promSample{labels: labels, value: value}
		}
	}
	e.mu.Lock()
	e.latest = snapshot
	e.mu.Unlock()
	return nil
}

func (e *PrometheusExporter) handle(w http.ResponseWriter, _ *http.Request) {
	e.mu.RLock()
	snapshot := make(map[string]promSample, len(e.latest))
	for key, sample := range e.latest {
		snapshot[key] = sample
	}
	e.mu.RUnlock()

	w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	names := map[string]bool{}
	for key := range snapshot {
		names[strings.SplitN(key, "\x00", 2)[0]] = true
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)
	for _, name := range ordered {
		_, _ = fmt.Fprintf(w, "# TYPE %s gauge\n", name)
		for key, sample := range snapshot {
			if strings.SplitN(key, "\x00", 2)[0] != name {
				continue
			}
			_, _ = fmt.Fprintf(w, "%s%s %s\n", name, renderLabels(sample.labels), strconv.FormatFloat(sample.value, 'f', -1, 64))
		}
	}
}

func prometheusName(name, unit string) string {
	clean := strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			return r
		default:
			return '_'
		}
	}, name)
	if unit != "" {
		clean += "_" + strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' {
				return r
			}
			return '_'
		}, unit)
	}
	return clean
}

func stableLabels(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, key := range keys {
		b.WriteString(key)
		b.WriteByte('=')
		b.WriteString(labels[key])
		b.WriteByte(';')
	}
	return b.String()
}

func renderLabels(labels map[string]string) string {
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"=\""+promEscape(labels[key])+"\"")
	}
	if len(parts) == 0 {
		return ""
	}
	return "{" + strings.Join(parts, ",") + "}"
}

func promEscape(value string) string {
	replacer := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "\n", "\\n")
	return replacer.Replace(value)
}

func (e *PrometheusExporter) Close() error {
	if e.server == nil {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return e.server.Shutdown(ctx)
}
