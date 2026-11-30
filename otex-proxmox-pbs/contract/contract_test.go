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

func TestContractMetadataIsStable(t *testing.T) {
	if Source != "otex-proxmox-pbs" {
		t.Fatalf("unexpected source: %s", Source)
	}
	if ContractVersion != "proxmox_pbs.inventory.v1.0.0" {
		t.Fatalf("unexpected contract: %s", ContractVersion)
	}
	if ModuleVersion != "0.1.0" {
		t.Fatalf("unexpected module version: %s", ModuleVersion)
	}
}

func TestValidateRejectsDuplicateObservation(t *testing.T) {
	batch := NewBatch()
	obs := NewObservation("datastore", "local", "local")
	batch.Observations = append(batch.Observations, obs, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate observation to be rejected")
	}
}

func TestValidateRejectsInvalidMetricName(t *testing.T) {
	batch := NewBatch()
	obs := NewObservation("server", "server", "pbs")
	obs.Set("Bad-Name", TypeGauge, "count", 1)
	batch.Observations = append(batch.Observations, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected invalid metric name to be rejected")
	}
}

func TestValidateRejectsDuplicateDiscovery(t *testing.T) {
	batch := NewBatch()
	batch.AddDiscovery("datastore", []map[string]string{{"id": "local"}})
	if err := batch.Validate(); err != nil {
		t.Fatalf("expected discovery to be valid: %v", err)
	}
	batch.Discoveries = append(batch.Discoveries, Discovery{Name: "datastore"})
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate discovery name to be rejected")
	}
}

func TestMergeObservation(t *testing.T) {
	batch := NewBatch()
	first := NewObservation("datastore", "local", "local")
	first.Set("used_bytes", TypeGauge, "bytes", 100)
	second := NewObservation("datastore", "local", "local")
	second.Set("total_bytes", TypeGauge, "bytes", 200)
	batch.MergeObservation(first)
	batch.MergeObservation(second)
	if len(batch.Observations) != 1 {
		t.Fatalf("expected one merged observation, got %d", len(batch.Observations))
	}
	if len(batch.Observations[0].Metrics) != 2 {
		t.Fatalf("expected two merged metrics, got %d", len(batch.Observations[0].Metrics))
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
			t.Errorf("Float(%v) = %v, %v; want %v", tc.value, got, ok, tc.want)
		}
		if text := String(tc.value); text != tc.text {
			t.Errorf("String(%v) = %q; want %q", tc.value, text, tc.text)
		}
	}
}
