package contract

import "testing"

func TestMetadataIsStable(t *testing.T) {
	if Source != "otex-proxmox-ve" {
		t.Fatalf("unexpected source: %q", Source)
	}
	if ContractVersion != "proxmox_ve.inventory.v1.0.0" {
		t.Fatalf("unexpected contract: %q", ContractVersion)
	}
	if ModuleVersion != "0.1.0" {
		t.Fatalf("unexpected module version: %q", ModuleVersion)
	}
}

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
	obs := NewObservation("vm", "100", "vm1")
	batch.Observations = append(batch.Observations, obs, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate observation to be rejected")
	}
}

func TestValidateRejectsInvalidMetricName(t *testing.T) {
	batch := NewBatch()
	obs := NewObservation("cluster", "cluster", "pve")
	obs.Set("Bad-Name", TypeGauge, "count", 1)
	batch.Observations = append(batch.Observations, obs)
	if err := batch.Validate(); err == nil {
		t.Fatal("expected invalid metric name to be rejected")
	}
}

func TestValidateRejectsDuplicateDiscovery(t *testing.T) {
	batch := NewBatch()
	batch.AddDiscovery("vm", []map[string]string{{"id": "100"}})
	batch.AddDiscovery("vm", []map[string]string{{"id": "100"}})
	if err := batch.Validate(); err != nil {
		t.Fatalf("expected replaced discovery to be valid: %v", err)
	}
	batch.Discoveries = append(batch.Discoveries, Discovery{Name: "vm"})
	if err := batch.Validate(); err == nil {
		t.Fatal("expected duplicate discovery name to be rejected")
	}
}

func TestMergeObservation(t *testing.T) {
	batch := NewBatch()
	first := NewObservation("vm", "100", "vm1")
	first.Set("cpu_usage", TypeGauge, "fraction", 0.1)
	first.SetLabel("node", "pve")
	second := NewObservation("vm", "100", "vm1")
	second.Set("memory_max_bytes", TypeGauge, "bytes", 1024)
	second.SetLabel("status", "running")
	batch.MergeObservation(first)
	batch.MergeObservation(second)
	if len(batch.Observations) != 1 {
		t.Fatalf("expected one merged observation, got %d", len(batch.Observations))
	}
	merged := batch.Observations[0]
	if len(merged.Metrics) != 2 || merged.Labels["node"] != "pve" || merged.Labels["status"] != "running" {
		t.Fatalf("merge failed: %#v", merged)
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
