package contract

import (
	"strings"
	"testing"
	"time"
)

func TestBatchValidate(t *testing.T) {
	batch := NewBatch("otex-test", "test.contract.v1.0.0")
	obs := NewObservation("otex-test", "test.contract.v1.0.0", "host", "host", "node")
	obs.Set("cpu_percent", TypeGauge, "percent", 42.5)
	batch.MergeObservation(obs)
	batch.AddLog(NewLogRecord("otex-test", "test.contract.v1.0.0", "host", "host", "INFO", 9, "hello"))
	batch.AddTrace(NewTraceSpan("otex-test", "test.contract.v1.0.0", "trace", "span", "collect.cpu", "INTERNAL", time.Now(), time.Now()))
	if err := batch.Validate(); err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
}

func TestBatchRejectsInvalidData(t *testing.T) {
	tests := map[string]func(*Batch){
		"missing source":   func(b *Batch) { b.Source = "" },
		"missing version":  func(b *Batch) { b.ContractVersion = "" },
		"duplicate entity": func(b *Batch) { b.Observations = append(b.Observations, b.Observations[0]) },
		"invalid metric name": func(b *Batch) {
			obs := NewObservation("otex-test", "test.contract.v1.0.0", "host", "host", "node")
			obs.Set("Bad-Name", TypeGauge, "", 1)
			b.MergeObservation(obs)
		},
		"mismatched log source": func(b *Batch) {
			record := NewLogRecord("otex-test", "test.contract.v1.0.0", "host", "host", "INFO", 9, "hello")
			record.Source = "other"
			b.AddLog(record)
		},
	}
	for name, mutate := range tests {
		t.Run(name, func(t *testing.T) {
			batch := NewBatch("otex-test", "test.contract.v1.0.0")
			obs := NewObservation("otex-test", "test.contract.v1.0.0", "host", "host", "node")
			batch.MergeObservation(obs)
			mutate(&batch)
			if err := batch.Validate(); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestLogAndTraceBatchValidation(t *testing.T) {
	logs := NewLogBatch("otex-test", "test.contract.v1.0.0")
	logs.Records = append(logs.Records, NewLogRecord("otex-test", "test.contract.v1.0.0", "host", "host", "INFO", 9, strings.Repeat("x", 3)))
	if err := logs.Validate(); err != nil {
		t.Fatalf("LogBatch.Validate() error = %v", err)
	}
	traces := NewTraceBatch("otex-test", "test.contract.v1.0.0")
	traces.Spans = append(traces.Spans, NewTraceSpan("otex-test", "test.contract.v1.0.0", "t", "s", "collect", "INTERNAL", time.Now(), time.Now()))
	if err := traces.Validate(); err != nil {
		t.Fatalf("TraceBatch.Validate() error = %v", err)
	}
}
