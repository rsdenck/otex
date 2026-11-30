package collector

import (
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
)

func TestParseKVAndModels(t *testing.T) {
	fields := parseKV("virtio=AA:BB,bridge=vmbr0,mtu=1500,firewall=1")
	if fields["bridge"] != "vmbr0" || fields["mtu"] != "1500" {
		t.Fatalf("parseKV() = %#v", fields)
	}
	if got := firstModel("virtio=AA:BB,bridge=vmbr0"); got != "" {
		t.Fatalf("firstModel() = %q", got)
	}
	if got := firstModel("model=virtio,bridge=vmbr0"); got != "virtio" {
		t.Fatalf("firstModel() = %q", got)
	}
	if got := firstToken("local-lvm:vm-100-disk-0,size=32G"); got != "local-lvm" {
		t.Fatalf("firstToken() = %q", got)
	}
}

func TestRedactionHelpersNeverReturnSecrets(t *testing.T) {
	secret := "PVEAPIToken=unit@pve!unitid=unitsecret123"
	inputs := []string{
		"failed with " + secret,
		"password=hidden-value and token=hidden-token",
		"Authorization: Bearer hidden-bearer",
		"control\x00characters",
	}
	for _, input := range inputs {
		got := client.Redact(input)
		for _, needle := range []string{"unitsecret123", "hidden-value", "hidden-token", "hidden-bearer", "\x00"} {
			if strings.Contains(got, needle) {
				t.Errorf("Redact(%q) kept %q: %q", input, needle, got)
			}
		}
	}
	if got := redactForExport("token=abc123"); strings.Contains(got, "abc123") {
		t.Fatalf("redactForExport() = %q", got)
	}
}

func TestSensitiveConfigKeysAreSkipped(t *testing.T) {
	for _, key := range []string{"cipassword", "password", "ssh-public-keys", "api_token", "sshkeys"} {
		if !sensitiveKeyCheck.MatchString(key) {
			t.Errorf("sensitive config key %q is not filtered", key)
		}
	}
	for _, key := range []string{"net0", "scsi0", "rootfs", "memory"} {
		if sensitiveKeyCheck.MatchString(key) {
			t.Errorf("benign config key %q is filtered", key)
		}
	}
}
