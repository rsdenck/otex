package exporter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

type otlpValue struct {
	StringValue *string  `json:"stringValue,omitempty"`
	DoubleValue *float64 `json:"asDouble,omitempty"`
}

type otlpAttribute struct {
	Key   string    `json:"key"`
	Value otlpValue `json:"value"`
}

type otlpDataPoint struct {
	Attributes   []otlpAttribute `json:"attributes,omitempty"`
	TimeUnixNano string          `json:"timeUnixNano"`
	AsDouble     float64         `json:"asDouble"`
}

type otlpMetric struct {
	Name  string `json:"name"`
	Unit  string `json:"unit,omitempty"`
	Gauge struct {
		DataPoints []otlpDataPoint `json:"dataPoints"`
	} `json:"gauge"`
}

type otlpScopeMetrics struct {
	Scope   map[string]any `json:"scope"`
	Metrics []otlpMetric   `json:"metrics"`
}

type otlpResourceMetrics struct {
	Resource     map[string]any     `json:"resource"`
	ScopeMetrics []otlpScopeMetrics `json:"scopeMetrics"`
}

type otlpPayload struct {
	ResourceMetrics []otlpResourceMetrics `json:"resourceMetrics"`
}

// OTLPExporter posts metrics to an OTLP/HTTP JSON receiver. gRPC is not
// implemented; consumers that need it should place an OTel Collector in front.
type OTLPExporter struct {
	cfg    config.OTLPConfig
	client *http.Client
	logger *slog.Logger
}

// NewOTLP creates an OTLP/HTTP JSON exporter.
func NewOTLP(cfg config.OTLPConfig, logger *slog.Logger) *OTLPExporter {
	if logger == nil {
		logger = slog.Default()
	}
	return &OTLPExporter{
		cfg:    cfg,
		client: &http.Client{Timeout: 15 * time.Second},
		logger: logger,
	}
}

func (e *OTLPExporter) Name() string { return "otlp" }

func (e *OTLPExporter) Start(context.Context) error { return nil }

func (e *OTLPExporter) Export(ctx context.Context, batch contract.Batch) error {
	payload, err := BuildOTLPPayload(batch)
	if err != nil {
		return err
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal otlp payload: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, e.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create otlp request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "otex-podman/0.1.0")
	for key, value := range e.cfg.Headers {
		req.Header.Set(key, value)
	}
	resp, err := e.client.Do(req)
	if err != nil {
		return fmt.Errorf("post otlp metrics: %w", err)
	}
	defer resp.Body.Close()
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("otlp status %d: %s", resp.StatusCode, string(responseBody))
	}
	e.logger.Debug("otlp batch accepted", "status", resp.StatusCode)
	return nil
}

func (e *OTLPExporter) Close() error {
	e.client.CloseIdleConnections()
	return nil
}

// BuildOTLPPayload converts numeric metrics to OTLP/HTTP JSON resource metrics.
// String metrics are delivered by the JSON and Zabbix adapters; OTLP numeric
// gauges avoid synthesising semantic information from free-form text.
func BuildOTLPPayload(batch contract.Batch) (otlpPayload, error) {
	metrics := []otlpMetric{}
	for _, obs := range batch.SortedObservations() {
		for _, name := range SortedMetricNames(obs) {
			metric := obs.Metrics[name]
			value, ok := contract.Float(metric.Value)
			if !ok {
				continue
			}
			out := otlpMetric{Name: "podman_" + obs.Entity + "_" + name, Unit: metric.Unit}
			point := otlpDataPoint{
				Attributes:   otlpAttributes(obs),
				TimeUnixNano: strconv.FormatInt(obs.TimestampNS, 10),
				AsDouble:     value,
			}
			out.Gauge.DataPoints = []otlpDataPoint{point}
			metrics = append(metrics, out)
		}
	}
	if len(metrics) == 0 {
		return otlpPayload{}, fmt.Errorf("batch has no numeric metrics for OTLP")
	}
	hostName := "podman-host"
	if len(batch.Observations) > 0 && batch.Observations[0].Name != "" {
		hostName = batch.Observations[0].Name
	}
	return otlpPayload{
		ResourceMetrics: []otlpResourceMetrics{{
			Resource: map[string]any{"attributes": []otlpAttribute{
				stringAttribute("service.name", "otex-podman"),
				stringAttribute("service.version", contract.ModuleVersion),
				stringAttribute("source", batch.Source),
				stringAttribute("contract_version", batch.ContractVersion),
				stringAttribute("host.name", hostName),
			}},
			ScopeMetrics: []otlpScopeMetrics{{
				Scope:   map[string]any{"name": "otex-podman", "version": contract.ModuleVersion},
				Metrics: metrics,
			}},
		}},
	}, nil
}

func otlpAttributes(obs contract.Observation) []otlpAttribute {
	attributes := []otlpAttribute{
		stringAttribute("entity", obs.Entity),
		stringAttribute("resource_id", obs.ID),
	}
	if obs.Name != "" {
		attributes = append(attributes, stringAttribute("resource_name", obs.Name))
	}
	for key, value := range obs.Labels {
		attributes = append(attributes, stringAttribute(key, value))
	}
	return attributes
}

func stringAttribute(key, value string) otlpAttribute {
	copyValue := value
	return otlpAttribute{Key: key, Value: otlpValue{StringValue: &copyValue}}
}
