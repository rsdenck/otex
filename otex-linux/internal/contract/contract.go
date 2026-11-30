// Package contract binds otex-linux to the shared backend-neutral OTEX
// telemetry contract. All validation and serialisation live in the Go SDK.
package contract

import (
	"time"

	sdk "github.com/rsdenck/otex/sdk/go/contract"
)

const (
	// Source identifies the OTEX module that produced an observation.
	Source = "otex-linux"
	// ContractVersion is the semantic version of this module's contract.
	ContractVersion = "linux.inventory.v1.0.0"
)

type (
	MetricType  = sdk.MetricType
	Metric      = sdk.Metric
	Observation = sdk.Observation
	Discovery   = sdk.Discovery
	Batch       = sdk.Batch
	LogRecord   = sdk.LogRecord
	TraceSpan   = sdk.TraceSpan
)

const (
	TypeGauge   = sdk.TypeGauge
	TypeCounter = sdk.TypeCounter
	TypeInfo    = sdk.TypeInfo
)

func NewBatch() Batch { return sdk.NewBatch(Source, ContractVersion) }

func NewObservation(entity, id, name string) Observation {
	return sdk.NewObservation(Source, ContractVersion, entity, id, name)
}

func NewLogRecord(entity, id, severity string, severityNumber int, body string) LogRecord {
	return sdk.NewLogRecord(Source, ContractVersion, entity, id, severity, severityNumber, body)
}

func NewTraceSpan(traceID, spanID, name, kind string, start, end time.Time) TraceSpan {
	return sdk.NewTraceSpan(Source, ContractVersion, traceID, spanID, name, kind, start, end)
}

func Float(v any) (float64, bool) { return sdk.Float(v) }
func String(v any) string         { return sdk.String(v) }
