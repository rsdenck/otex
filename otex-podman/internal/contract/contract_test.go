package contract

import "testing"

func TestNewBatchIsValid(t *testing.T) {
	batch := NewBatch()
	if err := batch.Validate(); err != nil {
		t.Fatalf("expected default batch to be valid: %v", err)
	}
	if batch.Source != Source || batch.ContractVersion != ContractVersion {
		t.Fatalf("unexpected source/contract: %s/%s", batch.Source, batch.ContractVersion)
	}
}

func TestValidateRejectsDuplicateObservation(t *testing.T) {
	batch := NewBatch()
	obs := NewObservation("container", "abc", "web")
	batch.Observations = append(batch.Observations, obs, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate observation to be rejected")
	}
}

func TestValidateRejectsInvalidMetricName(t *testing.T) {
	batch := NewBatch()
	obs := NewObservation("host", "host", "node")
	obs.Set("Bad-Name", TypeGauge, "count", 1)
	batch.Observations = append(batch.Observations, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected invalid metric name to be rejected")
	}
}

func TestValidateRejectsDuplicateDiscovery(t *testing.T) {
	batch := NewBatch()
	batch.AddDiscovery("container", []map[string]string{{"id": "1"}})
	batch.AddDiscovery("container", []map[string]string{{"id": "1"}})
	// AddDiscovery replaces, so the batch is still valid.
	if err := batch.Validate(); err != nil {
		t.Fatalf("expected replaced discovery to be valid: %v", err)
	}
	batch.Discoveries = append(batch.Discoveries, Discovery{Name: "container"})
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate discovery name to be rejected")
	}
}

func TestMergeObservation(t *testing.T) {
	batch := NewBatch()
	first := NewObservation("container", "abc", "web")
	first.Set("cpu_percent", TypeGauge, "percent", 1.0)
	first.SetLabel("image", "alpine")
	second := NewObservation("container", "abc", "web")
	second.Set("memory_usage_bytes", TypeGauge, "bytes", 1024)
	second.SetLabel("pod_id", "pod-1")
	batch.MergeObservation(first)
	batch.MergeObservation(second)

	if len(batch.Observations) != 1 {
		t.Fatalf("expected one merged observation, got %d", len(batch.Observations))
	}
	merged := batch.Observations[0]
	if len(merged.Metrics) != 2 {
		t.Fatalf("expected 2 merged metrics, got %d", len(merged.Metrics))
	}
	if merged.Labels["image"] != "alpine" || merged.Labels["pod_id"] != "pod-1" {
		t.Fatalf("labels were not merged: %#v", merged.Labels)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("merged batch is invalid: %v", err)
	}
}

func TestFloatAndString(t *testing.T) {
	cases := []struct {
		value any
		want  float64
		text  string
	}{
		{float64(1.5), 1.5, "1.5"},
		{int64(7), 7, "7"},
		{true, 1, "true"},
		{"3.25", 3.25, "3.25"},
	}
	for _, tc := range cases {
		got, ok := Float(tc.value)
		if !ok || got != tc.want {
			t.Errorf("Float(%v) = %v, %v; want %v, true", tc.value, got, ok, tc.want)
		}
		if text := String(tc.value); text != tc.text {
			t.Errorf("String(%v) = %q; want %q", tc.value, text, tc.text)
		}
	}
}

func TestSortedObservationsIsDeterministic(t *testing.T) {
	batch := NewBatch()
	batch.MergeObservation(NewObservation("pod", "b", "two"))
	batch.MergeObservation(NewObservation("container", "a", "one"))
	got := batch.SortedObservations()
	if got[0].Entity != "container" || got[1].Entity != "pod" {
		t.Fatalf("unexpected sort order: %#v", got)
	}
}
