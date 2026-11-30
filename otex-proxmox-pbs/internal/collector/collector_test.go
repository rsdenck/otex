package collector

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
)

const fixtureToken = "fixture@pbs!readonly=unit-test-credential"

type fixtureOptions struct {
	responses map[string]any
	failPaths map[string]int
	onRequest func(r *http.Request) (any, bool)
}

func defaultFixtureResponses() map[string]any {
	return map[string]any{
		"/api2/json/version": map[string]any{"version": "8.2.0", "release": "8.2", "repoid": "repo"},
		"/api2/json/status/datastore-usage": []any{
			map[string]any{"store": "backup", "used": 100, "avail": 200},
		},
		"/api2/json/status/metrics": map[string]any{"status": map[string]any{"uptime": 100}},
		"/api2/json/admin/datastore": []any{
			map[string]any{"store": "backup", "mount-status": "OK", "backend-type": "local", "maintenance": false},
		},
		"/api2/json/admin/datastore/backup/status": map[string]any{
			"total": 1000, "used": 400, "avail": 600, "backend-type": "local",
			"counts":    map[string]any{"vm": map[string]any{"groups": 2, "snapshots": 5}},
			"gc-status": map[string]any{"disk-bytes": 10, "upid": "UPID:pbs1:gc"},
		},
		"/api2/json/nodes": []any{map[string]any{"node": "pbs1", "status": "online"}},
		"/api2/json/nodes/pbs1/tasks": []any{map[string]any{
			"upid": "UPID:pbs1:00000001", "type": "backup", "status": "ok",
			"starttime": 1730000000, "endtime": 1730000100,
		}},
		"/api2/json/access/users":     []any{map[string]any{"userid": "readonly@pbs", "enable": 1, "expire": 0}},
		"/api2/json/access/roles":     []any{map[string]any{"roleid": "PBSReadOnly", "privs": []any{"datastore.audit"}}},
		"/api2/json/access/acl":       []any{map[string]any{"path": "/datastore/backup", "roleid": "PBSReadOnly", "userid": "readonly@pbs"}},
		"/api2/json/config":           map[string]any{"notify": map[string]any{"from-user": "root@pam"}},
		"/api2/json/config/datastore": []any{map[string]any{"store": "backup"}},
		"/api2/json/config/remote": []any{map[string]any{
			"name": "remote-a", "host": "pbs.example.test", "port": 8007,
			"auth-id": "user@pbs", "token": "hidden", "fingerprint": "aa:bb",
		}},
		"/api2/json/config/sync":   []any{map[string]any{"id": "sync-a", "remote": "remote-a", "local-store": "backup", "schedule": "daily"}},
		"/api2/json/config/verify": []any{map[string]any{"id": "verify-a", "store": "backup", "schedule": "weekly"}},
		"/api2/json/config/tape-backup-job": []any{map[string]any{
			"id": "tape-a", "store": "backup",
		}},
		"/api2/json/config/changer":                   []any{map[string]any{"name": "changer-a"}},
		"/api2/json/config/drive":                     []any{map[string]any{"name": "drive-a"}},
		"/api2/json/config/media-pool":                []any{map[string]any{"name": "pool-a", "allocation": "max-protection"}},
		"/api2/json/config/metrics":                   []any{map[string]any{"id": "metrics-a", "server": "stats.example.test", "port": 8086}},
		"/api2/json/admin/datastore/backup/namespace": []any{map[string]any{"ns": "tenant"}},
		"/api2/json/admin/datastore/backup/groups": []any{map[string]any{
			"backup-type": "vm", "backup-id": "101", "backup-count": 2, "last-backup": 1730000000,
		}},
		"/api2/json/admin/datastore/backup/snapshots": []any{map[string]any{
			"backup-type": "vm", "backup-id": "101", "backup-time": 1730000000,
			"size": 1024, "protected": 0, "verification": map[string]any{"state": "ok"},
		}},
		"/api2/json/admin/datastore/backup/gc": map[string]any{
			"state": "ok", "disk-chunks": 12, "pending-chunks": 2, "used-chunks": 10,
			"total-chunks": 12, "disk-bytes": 1000, "pending-bytes": 100,
			"removed-chunks": 0, "removed-bytes": 0, "removed-bad": 0, "still-bad": 0,
			"index-file-count": 1, "index-data-bytes": 50,
			"last-run-state": "ok", "last-run-endtime": 1730000000, "next-run": 1730001000,
		},
		"/api2/json/admin/datastore/backup/active-operations": map[string]any{"backup": 1},
		"/api2/json/admin/sync": []any{map[string]any{
			"id": "sync-a", "store": "backup", "remote": "remote-a",
			"last-run-state": "ok", "last-run-endtime": 1730000000, "next-run": 1730001000,
		}},
		"/api2/json/admin/verify": []any{map[string]any{
			"id": "verify-a", "store": "backup", "last-run-state": "ok",
			"last-run-endtime": 1730000000, "next-run": 1730002000,
		}},
		"/api2/json/nodes/pbs1/status": map[string]any{
			"uptime": 100, "cpu": 0.1, "wait": 0.01,
			"cpuinfo":        map[string]any{"cpus": 8, "sockets": 1, "model": "Xeon"},
			"memory":         map[string]any{"total": 1000, "used": 400, "free": 600},
			"swap":           map[string]any{"total": 100, "used": 0},
			"root":           map[string]any{"total": 500, "used": 200},
			"boot-info":      map[string]any{"secureboot": 1},
			"current-kernel": map[string]any{"release": "6.1"},
			"loadavg":        []any{0.1, 0.2, 0.3},
		},
		"/api2/json/nodes/pbs1/disks/list": []any{map[string]any{
			"name": "sda", "devpath": "/dev/sda", "size": 1000, "rpm": 7200,
			"disk-type": "SSD", "status": "OK",
		}},
		"/api2/json/nodes/pbs1/disks/zfs": []any{map[string]any{
			"name": "rpool", "health": "ONLINE", "size": 1000, "free": 600, "alloc": 400,
		}},
		"/api2/json/nodes/pbs1/network": []any{map[string]any{
			"name": "eno1", "active": 1, "autostart": 1, "mtu": 1500,
			"method": "static", "type": "ether",
		}},
		"/api2/json/nodes/pbs1/services": []any{map[string]any{
			"service": "proxmox-backup", "state": "running", "desc": "PBS",
		}},
		"/api2/json/nodes/pbs1/config": map[string]any{
			"task-log-max-days": 30, "acmedomain0": "example.test",
		},
		"/api2/json/nodes/pbs1/subscription": map[string]any{
			"status": "Active", "productname": "Premium", "checktime": 1730000000,
			"nextduedate": 1740000000, "key": "SECRET-KEY", "signature": "SECRET-SIGNATURE",
		},
		"/api2/json/nodes/pbs1/certificates/info": []any{map[string]any{
			"filename": "pbs.pem", "subject": "CN=pbs", "issuer": "CN=ca",
			"public-key-bits": 2048, "notbefore": 1700000000, "notafter": 1760000000,
			"pem": "SECRET-PEM",
		}},
		"/api2/json/tape/drive": []any{map[string]any{
			"name": "drive-a", "state": "loaded", "model": "LTO8",
			"vendor": "Vendor", "serial": "S-1", "changer": "changer-a",
		}},
		"/api2/json/tape/media/list": []any{map[string]any{
			"uuid": "uuid-1", "label-text": "LABEL1", "status": "ok",
			"pool": "pool-a", "bytes-used": 100, "ctime": 1700000000, "expired": 0,
		}},
		"/api2/json/tape/backup": []any{map[string]any{
			"id": "tape-a", "store": "backup", "pool": "pool-a", "drive": "drive-a",
			"last-run-state": "ok", "last-run-endtime": 1730000000, "next-run": 1730003000,
		}},
		"/api2/json/tape/changer": []any{map[string]any{
			"name": "changer-a", "model": "CH", "vendor": "V", "serial": "S-2",
		}},
	}
}

func newFixtureServer(t *testing.T, opts fixtureOptions) *httptest.Server {
	t.Helper()
	responses := defaultFixtureResponses()
	for path, value := range opts.responses {
		responses[path] = value
	}
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if code, ok := opts.failPaths[r.URL.Path]; ok {
			http.Error(w, "endpoint failure "+fixtureToken, code)
			return
		}
		value, ok := responses[r.URL.Path]
		if opts.onRequest != nil {
			if custom, handled := opts.onRequest(r); handled {
				value, ok = custom, true
			}
		}
		if !ok {
			value = map[string]any{}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(map[string]any{"data": value}); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
}

func fixtureConfig(t *testing.T, endpoint string) config.Config {
	t.Helper()
	cfg := config.Default()
	cfg.Endpoint = endpoint
	cfg.HostName = "pbs-test"
	cfg.Auth = config.AuthConfig{TokenEnv: "OTEX_PROXMOX_PBS_TEST_TOKEN"}
	cfg.Retry.MaxAttempts = 1
	cfg.CacheTTL = 0
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	return cfg
}

func newFixtureCollector(t *testing.T, srv *httptest.Server, cfg config.Config) *Collector {
	t.Helper()
	api, err := client.New(cfg, nil)
	if err != nil {
		t.Fatalf("client.New: %v", err)
	}
	t.Cleanup(func() { _ = api.Close() })
	return New(cfg, api, nil)
}

func observationByID(batch *contract.Batch, entity, id string) *contract.Observation {
	for i := range batch.Observations {
		if batch.Observations[i].Entity == entity && batch.Observations[i].ID == id {
			return &batch.Observations[i]
		}
	}
	return nil
}

func findDiscovery(batch *contract.Batch, name string) []map[string]string {
	for _, discovery := range batch.Discoveries {
		if discovery.Name == name {
			return discovery.Data
		}
	}
	return nil
}

func TestRedactTextAndSafeText(t *testing.T) {
	value := "failed for " + fixtureToken + "\nnext line"
	if got := RedactText(value); strings.Contains(got, "unit-test-credential") || strings.ContainsAny(got, "\r\n") {
		t.Errorf("RedactText = %q", got)
	}
	if got := SafeText(value); strings.Contains(got, "unit-test-credential") || strings.ContainsAny(got, "\r\n") {
		t.Errorf("SafeText = %q", got)
	}
}

func TestCollectAppliesDatastoreFilters(t *testing.T) {
	srv := newFixtureServer(t, fixtureOptions{
		responses: map[string]any{
			"/api2/json/admin/datastore": []any{
				map[string]any{"store": "backup", "mount-status": "OK"},
				map[string]any{"store": "excluded-store", "mount-status": "OK"},
			},
		},
	})
	defer srv.Close()

	cfg := fixtureConfig(t, srv.URL)
	cfg.Filters.DatastoreExclude = "excluded-store"
	batch, err := newFixtureCollector(t, srv, cfg).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if observationByID(&batch, "datastore", "excluded-store") != nil {
		t.Error("excluded datastore was collected")
	}
	for _, row := range findDiscovery(&batch, "datastore") {
		if row["id"] == "excluded-store" {
			t.Error("excluded datastore was discovered")
		}
	}
	if observationByID(&batch, "datastore", "backup") == nil {
		t.Error("allowed datastore was not collected")
	}
}

func TestCollectPartialFailureIsDegraded(t *testing.T) {
	srv := newFixtureServer(t, fixtureOptions{
		failPaths: map[string]int{"/api2/json/admin/datastore": http.StatusUnauthorized},
	})
	defer srv.Close()

	batch, err := newFixtureCollector(t, srv, fixtureConfig(t, srv.URL)).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect should degrade: %v", err)
	}
	server := observationByID(&batch, "server", "server")
	if server == nil {
		t.Fatal("server observation missing")
	}
	if server.Status != "degraded" {
		t.Errorf("server status = %q", server.Status)
	}
	for _, name := range []string{"collector_failures", "endpoint_failures"} {
		metric, ok := server.Metrics[name]
		value, converted := contract.Float(metric.Value)
		if !ok || !converted || value != 1 {
			t.Errorf("%s = %#v", name, metric)
		}
	}
	if strings.Contains(contract.String(server.Metrics["api_error"].Value), "unit-test-credential") {
		t.Error("token leaked into api_error metric")
	}
	var errorSpan bool
	for _, span := range batch.Traces {
		if span.StatusCode == "STATUS_CODE_ERROR" && strings.Contains(span.Name, "datastores") {
			errorSpan = true
		}
	}
	if !errorSpan {
		t.Error("missing error span for failed endpoint")
	}
}

func TestCollectEmitsContractSpans(t *testing.T) {
	srv := newFixtureServer(t, fixtureOptions{})
	defer srv.Close()

	batch, err := newFixtureCollector(t, srv, fixtureConfig(t, srv.URL)).Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect: %v", err)
	}
	if len(batch.Traces) == 0 {
		t.Fatal("no spans emitted")
	}
	for _, span := range batch.Traces {
		if span.ContractVersion != contract.ContractVersion || span.Source != contract.Source {
			t.Fatalf("unexpected span metadata: %#v", span)
		}
		if span.Attributes["contract"] != contract.ContractVersion {
			t.Errorf("span contract attribute = %q", span.Attributes["contract"])
		}
	}
}
