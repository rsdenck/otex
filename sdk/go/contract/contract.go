// Package contract defines the backend-neutral telemetry contract shared by
// all OTEX Go exporters. It has no dependency on Zabbix, Coroot or any other
// receiving system.
package contract

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MetricType is the semantic type of a metric.
type MetricType string

const (
	TypeGauge   MetricType = "gauge"
	TypeCounter MetricType = "counter"
	TypeInfo    MetricType = "info"
)

// Metric is a primitive measurement. Complex values must be flattened by the
// collector into deterministic primitive metrics.
type Metric struct {
	Name  string     `json:"name"`
	Type  MetricType `json:"type"`
	Unit  string     `json:"unit,omitempty"`
	Value any        `json:"value"`
}

// Observation describes one monitored entity at one point in time.
type Observation struct {
	Entity          string            `json:"entity"`
	ID              string            `json:"id"`
	Name            string            `json:"name,omitempty"`
	Timestamp       int64             `json:"timestamp"`
	TimestampNS     int64             `json:"timestamp_ns"`
	Source          string            `json:"source"`
	ContractVersion string            `json:"contract_version"`
	Status          string            `json:"status,omitempty"`
	Error           string            `json:"error,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	Metrics         map[string]Metric `json:"metrics"`
}

// Discovery carries low-cardinality identifiers. Backends decide how to render
// them; OTEX never assumes a specific rendering format.
type Discovery struct {
	Name string              `json:"name"`
	Data []map[string]string `json:"data"`
}

// LogRecord is a structured log line produced by a collector.
type LogRecord struct {
	Entity          string            `json:"entity"`
	ID              string            `json:"id"`
	Timestamp       int64             `json:"timestamp"`
	TimestampNS     int64             `json:"timestamp_ns"`
	Severity        string            `json:"severity"`
	SeverityNumber  int               `json:"severity_number"`
	Body            string            `json:"body"`
	Source          string            `json:"source"`
	ContractVersion string            `json:"contract_version"`
	Attributes      map[string]string `json:"attributes,omitempty"`
}

// TraceSpan represents an instrumentation span emitted by a collector.
type TraceSpan struct {
	TraceID          string            `json:"trace_id"`
	SpanID           string            `json:"span_id"`
	ParentSpanID     string            `json:"parent_span_id,omitempty"`
	Name             string            `json:"name"`
	Kind             string            `json:"kind"`
	StartTimestampNS int64             `json:"start_timestamp_ns"`
	EndTimestampNS   int64             `json:"end_timestamp_ns"`
	Source           string            `json:"source"`
	ContractVersion  string            `json:"contract_version"`
	StatusCode       string            `json:"status_code"`
	StatusMessage    string            `json:"status_message,omitempty"`
	Attributes       map[string]string `json:"attributes,omitempty"`
}

// Batch is the unit emitted by collectors and accepted by exporters. It carries
// all three OTLP signals so exporters can fan out without re-collecting.
type Batch struct {
	Source          string        `json:"source"`
	ContractVersion string        `json:"contract_version"`
	Timestamp       int64         `json:"timestamp"`
	TimestampNS     int64         `json:"timestamp_ns"`
	Observations    []Observation `json:"observations"`
	Discoveries     []Discovery   `json:"discoveries"`
	Logs            []LogRecord   `json:"logs,omitempty"`
	Traces          []TraceSpan   `json:"traces,omitempty"`
}

// LogBatch carries only structured log records. It is useful for exporters
// that fan out a single OTLP signal.
type LogBatch struct {
	Source          string      `json:"source"`
	ContractVersion string      `json:"contract_version"`
	Timestamp       int64       `json:"timestamp"`
	TimestampNS     int64       `json:"timestamp_ns"`
	Records         []LogRecord `json:"records"`
}

// TraceBatch carries only instrumentation spans.
type TraceBatch struct {
	Source          string      `json:"source"`
	ContractVersion string      `json:"contract_version"`
	Timestamp       int64       `json:"timestamp"`
	TimestampNS     int64       `json:"timestamp_ns"`
	Spans           []TraceSpan `json:"spans"`
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// NewBatch creates a batch stamped with the current time.
func NewBatch(source, contractVersion string) Batch {
	now := time.Now().UTC()
	return Batch{
		Source:          source,
		ContractVersion: contractVersion,
		Timestamp:       now.Unix(),
		TimestampNS:     now.UnixNano(),
	}
}

// NewObservation creates an observation for an entity.
func NewObservation(source, contractVersion, entity, id, name string) Observation {
	now := time.Now().UTC()
	return Observation{
		Entity:          entity,
		ID:              id,
		Name:            name,
		Timestamp:       now.Unix(),
		TimestampNS:     now.UnixNano(),
		Source:          source,
		ContractVersion: contractVersion,
		Labels:          map[string]string{},
		Metrics:         map[string]Metric{},
	}
}

// NewLogRecord creates a structured log record.
func NewLogRecord(source, contractVersion, entity, id, severity string, severityNumber int, body string) LogRecord {
	now := time.Now().UTC()
	return LogRecord{
		Entity:          entity,
		ID:              id,
		Timestamp:       now.Unix(),
		TimestampNS:     now.UnixNano(),
		Severity:        severity,
		SeverityNumber:  severityNumber,
		Body:            body,
		Source:          source,
		ContractVersion: contractVersion,
		Attributes:      map[string]string{},
	}
}

// NewTraceSpan creates an instrumentation span.
func NewTraceSpan(source, contractVersion, traceID, spanID, name, kind string, start, end time.Time) TraceSpan {
	return TraceSpan{
		TraceID:          traceID,
		SpanID:           spanID,
		Name:             name,
		Kind:             kind,
		StartTimestampNS: start.UnixNano(),
		EndTimestampNS:   end.UnixNano(),
		Source:           source,
		ContractVersion:  contractVersion,
		StatusCode:       "STATUS_CODE_UNSET",
		Attributes:       map[string]string{},
	}
}

// NewLogBatch creates a log-only batch stamped with the current time.
func NewLogBatch(source, contractVersion string) LogBatch {
	now := time.Now().UTC()
	return LogBatch{Source: source, ContractVersion: contractVersion, Timestamp: now.Unix(), TimestampNS: now.UnixNano()}
}

// NewTraceBatch creates a trace-only batch stamped with the current time.
func NewTraceBatch(source, contractVersion string) TraceBatch {
	now := time.Now().UTC()
	return TraceBatch{Source: source, ContractVersion: contractVersion, Timestamp: now.Unix(), TimestampNS: now.UnixNano()}
}

// Set adds or replaces a metric.
func (o *Observation) Set(name string, typ MetricType, unit string, value any) {
	o.Metrics[name] = Metric{Name: name, Type: typ, Unit: unit, Value: value}
}

// SetLabel adds a low-cardinality label.
func (o *Observation) SetLabel(key, value string) {
	if o.Labels == nil {
		o.Labels = map[string]string{}
	}
	if value != "" {
		o.Labels[key] = value
	}
}

// SetAttribute adds a low-cardinality log attribute.
func (r *LogRecord) SetAttribute(key, value string) {
	if r.Attributes == nil {
		r.Attributes = map[string]string{}
	}
	if value != "" {
		r.Attributes[key] = value
	}
}

// SetAttribute adds a low-cardinality span attribute.
func (s *TraceSpan) SetAttribute(key, value string) {
	if s.Attributes == nil {
		s.Attributes = map[string]string{}
	}
	if value != "" {
		s.Attributes[key] = value
	}
}

// Validate checks a batch against the contract.
func (b Batch) Validate() error {
	if strings.TrimSpace(b.Source) == "" || strings.TrimSpace(b.ContractVersion) == "" {
		return fmt.Errorf("source and contract_version are required")
	}
	if b.Timestamp <= 0 || b.TimestampNS <= 0 {
		return fmt.Errorf("batch timestamps must be positive")
	}

	seenObservations := map[string]bool{}
	for i, o := range b.Observations {
		key := o.Entity + "\x00" + o.ID
		if seenObservations[key] {
			return fmt.Errorf("duplicate observation %s/%s", o.Entity, o.ID)
		}
		seenObservations[key] = true
		if o.Entity == "" || o.ID == "" {
			return fmt.Errorf("observation %d: entity and id are required", i)
		}
		if o.Source != b.Source || o.ContractVersion != b.ContractVersion {
			return fmt.Errorf("observation %s/%s: source or contract_version mismatch", o.Entity, o.ID)
		}
		if o.Timestamp <= 0 || o.TimestampNS <= 0 {
			return fmt.Errorf("observation %s/%s: invalid timestamps", o.Entity, o.ID)
		}
		for name, m := range o.Metrics {
			if !namePattern.MatchString(name) || m.Name != name {
				return fmt.Errorf("observation %s/%s: invalid metric name %q", o.Entity, o.ID, name)
			}
			switch m.Type {
			case TypeGauge, TypeCounter, TypeInfo:
			default:
				return fmt.Errorf("observation %s/%s: metric %s has invalid type %q", o.Entity, o.ID, name, m.Type)
			}
			if err := validateValue(m.Value); err != nil {
				return fmt.Errorf("observation %s/%s: metric %s: %w", o.Entity, o.ID, name, err)
			}
		}
	}

	seenDiscoveries := map[string]bool{}
	for _, d := range b.Discoveries {
		if d.Name == "" || seenDiscoveries[d.Name] {
			return fmt.Errorf("invalid or duplicate discovery %q", d.Name)
		}
		seenDiscoveries[d.Name] = true
		for _, row := range d.Data {
			for key, value := range row {
				if !namePattern.MatchString(key) || strings.ContainsAny(value, "\r\n") {
					return fmt.Errorf("discovery %q: invalid key or value for %q", d.Name, key)
				}
			}
		}
	}

	if err := validateLogs(b.Source, b.ContractVersion, b.Logs); err != nil {
		return err
	}
	if err := validateTraces(b.Source, b.ContractVersion, b.Traces); err != nil {
		return err
	}
	return nil
}

// Validate checks a log-only batch.
func (b LogBatch) Validate() error {
	if strings.TrimSpace(b.Source) == "" || strings.TrimSpace(b.ContractVersion) == "" || b.TimestampNS <= 0 {
		return fmt.Errorf("source, contract_version and timestamp are required")
	}
	return validateLogs(b.Source, b.ContractVersion, b.Records)
}

// Validate checks a trace-only batch.
func (b TraceBatch) Validate() error {
	if strings.TrimSpace(b.Source) == "" || strings.TrimSpace(b.ContractVersion) == "" || b.TimestampNS <= 0 {
		return fmt.Errorf("source, contract_version and timestamp are required")
	}
	return validateTraces(b.Source, b.ContractVersion, b.Spans)
}

func validateLogs(source, contractVersion string, records []LogRecord) error {
	for i, record := range records {
		if record.Source != source || record.ContractVersion != contractVersion {
			return fmt.Errorf("log %d: source or contract_version mismatch", i)
		}
		if record.TimestampNS <= 0 || strings.TrimSpace(record.Body) == "" {
			return fmt.Errorf("log %d: timestamp and body are required", i)
		}
	}
	return nil
}

func validateTraces(source, contractVersion string, spans []TraceSpan) error {
	for i, span := range spans {
		if span.Source != source || span.ContractVersion != contractVersion {
			return fmt.Errorf("trace %d: source or contract_version mismatch", i)
		}
		if span.TraceID == "" || span.SpanID == "" || span.Name == "" || span.EndTimestampNS < span.StartTimestampNS {
			return fmt.Errorf("trace %d: invalid identifier or timestamps", i)
		}
	}
	return nil
}

func validateValue(v any) error {
	switch value := v.(type) {
	case string, bool, int, int64, float64:
		if f, ok := v.(float64); ok && math.IsNaN(f) {
			return fmt.Errorf("NaN is not allowed")
		}
		_ = value
		return nil
	default:
		return fmt.Errorf("unsupported value type %T", value)
	}
}

// MergeObservation adds an observation, merging metrics when entity and ID
// already exist.
func (b *Batch) MergeObservation(in Observation) {
	for i := range b.Observations {
		existing := &b.Observations[i]
		if existing.Entity != in.Entity || existing.ID != in.ID {
			continue
		}
		if in.Name != "" {
			existing.Name = in.Name
		}
		if in.Status != "" {
			existing.Status = in.Status
		}
		if in.Error != "" {
			existing.Error = in.Error
		}
		for k, v := range in.Labels {
			existing.SetLabel(k, v)
		}
		for k, v := range in.Metrics {
			existing.Metrics[k] = v
		}
		return
	}
	b.Observations = append(b.Observations, in)
}

// AddDiscovery replaces a discovery with the same name.
func (b *Batch) AddDiscovery(name string, data []map[string]string) {
	for i := range b.Discoveries {
		if b.Discoveries[i].Name == name {
			b.Discoveries[i].Data = data
			return
		}
	}
	b.Discoveries = append(b.Discoveries, Discovery{Name: name, Data: data})
}

// AddLog appends a structured log record.
func (b *Batch) AddLog(record LogRecord) { b.Logs = append(b.Logs, record) }

// AddTrace appends an instrumentation span.
func (b *Batch) AddTrace(span TraceSpan) { b.Traces = append(b.Traces, span) }

// SortedObservations returns observations in deterministic order.
func (b Batch) SortedObservations() []Observation {
	out := append([]Observation(nil), b.Observations...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Entity != out[j].Entity {
			return out[i].Entity < out[j].Entity
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Float returns a float64 representation of a metric value.
func Float(v any) (float64, bool) {
	switch value := v.(type) {
	case float64:
		return value, true
	case int64:
		return float64(value), true
	case int:
		return float64(value), true
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	case string:
		f, err := strconv.ParseFloat(value, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

// String returns a canonical string representation of a metric value.
func String(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(value, 10)
	case int:
		return strconv.Itoa(value)
	default:
		return fmt.Sprint(value)
	}
}
