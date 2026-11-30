// Package contract binds the Proxmox Backup Server module to the shared,
// backend-neutral OTEX telemetry contract. Validation and serialization live
// in the Go SDK so every adapter emits identical signals.
package contract

import (
	"time"

	sdk "github.com/rsdenck/otex/sdk/go/contract"
)

const (
	// Source identifies the OTEX module that produced an observation.
	Source = "otex-proxmox-pbs"
	// ContractVersion is the semantic version of this module's contract.
	ContractVersion = "proxmox_pbs.inventory.v1.0.0"
)

type (
	// MetricType is the semantic type of a metric.
	MetricType  = sdk.MetricType
	Metric      = sdk.Metric
	Observation = sdk.Observation
	Discovery   = sdk.Discovery
	Batch       = sdk.Batch
	LogRecord   = sdk.LogRecord
	TraceSpan   = sdk.TraceSpan
	LogBatch    = sdk.LogBatch
	TraceBatch  = sdk.TraceBatch
)

const (
	TypeGauge   = sdk.TypeGauge
	TypeCounter = sdk.TypeCounter
	TypeInfo    = sdk.TypeInfo
)

// NewBatch creates a batch stamped with the current time.
func NewBatch() Batch { return sdk.NewBatch(Source, ContractVersion) }

// NewObservation creates a valid observation for an entity.
func NewObservation(entity, id, name string) Observation {
	return sdk.NewObservation(Source, ContractVersion, entity, id, name)
}

// NewLogRecord creates a structured log record.
func NewLogRecord(entity, id, severity string, severityNumber int, body string) LogRecord {
	return sdk.NewLogRecord(Source, ContractVersion, entity, id, severity, severityNumber, body)
}

// NewTraceSpan creates an instrumentation span.
func NewTraceSpan(traceID, spanID, name, kind string, start, end time.Time) TraceSpan {
	return sdk.NewTraceSpan(Source, ContractVersion, traceID, spanID, name, kind, start, end)
}

// Float returns a float64 representation of a metric value.
func Float(v any) (float64, bool) { return sdk.Float(v) }

// String returns a canonical string representation of a metric value.
func String(v any) string { return sdk.String(v) }
