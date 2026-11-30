// Package contract exposes the versioned Proxmox VE contract to internal
// packages. The canonical definitions live in the public contract package so
// collectors and consumers share one source of truth.
package contract

import (
	"time"

	public "github.com/rsdenck/otex/otex-proxmox-ve/contract"
)

const (
	// Source identifies the OTEX module that produced an observation.
	Source = public.Source
	// ContractVersion is the semantic version of this module's contract.
	ContractVersion = public.ContractVersion
)

type (
	// MetricType is the semantic type of a metric.
	MetricType  = public.MetricType
	Metric      = public.Metric
	Observation = public.Observation
	Discovery   = public.Discovery
	Batch       = public.Batch
	LogRecord   = public.LogRecord
	TraceSpan   = public.TraceSpan
	LogBatch    = public.LogBatch
	TraceBatch  = public.TraceBatch
)

const (
	TypeGauge   = public.TypeGauge
	TypeCounter = public.TypeCounter
	TypeInfo    = public.TypeInfo
)

// NewBatch creates a batch stamped with the current time.
func NewBatch() Batch { return public.NewBatch() }

// NewObservation creates a valid observation for an entity.
func NewObservation(entity, id, name string) Observation {
	return public.NewObservation(entity, id, name)
}

// NewLogRecord creates a structured log record.
func NewLogRecord(entity, id, severity string, severityNumber int, body string) LogRecord {
	return public.NewLogRecord(entity, id, severity, severityNumber, body)
}

// NewTraceSpan creates an instrumentation span.
func NewTraceSpan(traceID, spanID, name, kind string, start, end time.Time) TraceSpan {
	return public.NewTraceSpan(traceID, spanID, name, kind, start, end)
}

// Float returns a float64 representation of a metric value.
func Float(v any) (float64, bool) { return public.Float(v) }

// String returns a canonical string representation of a metric value.
func String(v any) string { return public.String(v) }
