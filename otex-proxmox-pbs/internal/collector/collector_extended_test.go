package collector

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
)

func TestCollectExtendedEntitiesAndDiscoveries(t *testing.T) {
	srv := newFixtureServer(t, fixtureOptions{
		onRequest: func(r *http.Request) (any, bool) {
			if r.URL.Path != "/api2/json/admin/datastore/backup/snapshots" {
				return nil, false
			}
			namespace := r.URL.Query().Get("ns")
			if namespace == "" {
				namespace = "root"
			}
			return []any{map[string]any{
				"backup-type": "vm", "backup-id": "101", "backup-time": 1730000000,
				"size": 1024, "protected": 0, "namespace": namespace,
				"verification": map[string]any{"state": "ok"},
			}}, true
		},
	})
	defer srv.Close()

	batch, err := newFixtureCollector(t, srv, fixtureConfig(t, srv.URL)).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}

	for _, entity := range []string{
		"server", "datastore", "datastore_namespace", "snapshot", "backup_group", "chunk", "task",
		"remote", "sync_job", "verify_job", "tape_drive", "tape_media", "tape_pool", "node", "disk",
		"interface", "service", "user_metadata", "role", "certificate",
	} {
		if observationByID(&batch, entity, findAnyID(batch, entity)) == nil {
			t.Errorf("missing entity %q", entity)
		}
	}

	for _, name := range []string{
		"datastore", "namespace", "snapshot", "task", "remote",
		"sync_job", "verify_job", "tape_drive", "tape_media", "node_disk",
	} {
		if len(findDiscovery(&batch, name)) == 0 {
			t.Errorf("missing discovery %q", name)
		}
	}

	server := observationByID(&batch, "server", "server")
	for name, want := range map[string]float64{
		"collector_failures": 0,
		"endpoint_failures":  0,
		"api_available":      1,
	} {
		metric, ok := server.Metrics[name]
		value, converted := contract.Float(metric.Value)
		if !ok || !converted || value != want {
			t.Errorf("%s = %#v, want %v", name, metric, want)
		}
	}
	if batch.Source != contract.Source || batch.ContractVersion != contract.ContractVersion {
		t.Errorf("batch metadata = %s/%s", batch.Source, batch.ContractVersion)
	}

	encoded, err := json.Marshal(batch)
	if err != nil {
		t.Fatalf("marshal batch: %v", err)
	}
	for _, secret := range []string{"unit-test-credential", "SECRET-PEM", "SECRET-KEY", "SECRET-SIGNATURE"} {
		if strings.Contains(string(encoded), secret) {
			t.Errorf("secret %q leaked into observation", secret)
		}
	}
}

func TestCollectKeepsSnapshotsAcrossNamespaces(t *testing.T) {
	srv := newFixtureServer(t, fixtureOptions{})
	defer srv.Close()

	batch, err := newFixtureCollector(t, srv, fixtureConfig(t, srv.URL)).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	rows := findDiscovery(&batch, "snapshot")
	if len(rows) != 2 {
		t.Fatalf("snapshot discoveries = %d, want 2", len(rows))
	}
	namespaces := map[string]bool{}
	for _, row := range rows {
		namespaces[row["namespace"]] = true
	}
	if !namespaces["root"] || !namespaces["tenant"] {
		t.Errorf("namespaces = %#v", namespaces)
	}
}

func findAnyID(batch contract.Batch, entity string) string {
	for _, obs := range batch.Observations {
		if obs.Entity == entity {
			return obs.ID
		}
	}
	return ""
}
