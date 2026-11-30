package contract

import "testing"

func TestPublicMetadataIsStable(t *testing.T) {
	if Source != "otex-proxmox-ve" || ContractVersion != "proxmox_ve.inventory.v1.0.0" || ModuleVersion != "0.1.0" {
		t.Fatalf("unexpected metadata: %s/%s/%s", Source, ContractVersion, ModuleVersion)
	}
	if err := NewBatch().Validate(); err != nil {
		t.Fatalf("public batch is invalid: %v", err)
	}
}
