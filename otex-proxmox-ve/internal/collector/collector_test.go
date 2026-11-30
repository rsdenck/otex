package collector

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/config"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/contract"
)

const (
	fixtureQEMUSecret  = "qemu-password-value"
	fixtureLXCSecret   = "lxc-password-value"
	fixtureTokenSecret = "PVEAPIToken=unit@pve!unitid=unitsecret123"
)

func silentCollectorLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func mockAPI(t *testing.T, failPath string) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		respond := func(body string) {
			_, _ = w.Write([]byte(`{"data":` + body + `}`))
		}
		if failPath != "" && strings.Contains(path, failPath) {
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte("synthetic endpoint failure"))
			return
		}
		switch {
		case strings.HasSuffix(path, "/version"):
			respond(`{"version":"8.2.2","release":"8.2","repoid":"abc123","enable_cors":0}`)
		case strings.HasSuffix(path, "/cluster/status"):
			respond(`[{"type":"cluster","name":"pve-cluster","id":"pve","version":7,"quorate":1,"nodes":1},{"type":"node","name":"pve","id":"node/pve","online":1}]`)
		case strings.HasSuffix(path, "/cluster/resources"):
			if r.URL.Query().Get("type") == "storage" {
				respond(`[{"id":"storage/local","storage":"local","type":"dir","content":"backup,iso","active":1,"enabled":1,"shared":0,"total":1000,"used":400,"avail":600,"node":"pve"}]`)
				return
			}
			respond(`[{"vmid":100,"name":"vm1","type":"qemu","status":"running","node":"pve","cpus":2,"maxcpu":4,"cpu":0.25,"mem":512,"maxmem":2048,"disk":100,"maxdisk":4096,"uptime":500,"netin":10,"netout":20,"diskread":30,"diskwrite":40,"template":0},` +
				`{"vmid":101,"name":"ct1","type":"lxc","status":"running","node":"pve","cpus":1,"maxcpu":2,"cpu":0.1,"mem":256,"maxmem":1024,"disk":50,"maxdisk":2048,"uptime":400,"template":0}]`)
		case strings.HasSuffix(path, "/nodes"):
			respond(`[{"node":"pve","status":"online","id":"node/pve","cgroup_mode":"unified","level":"","maxcpu":8,"maxmem":16000,"mem":6000,"maxdisk":500000,"disk":120000,"uptime":9000}]`)
		case strings.HasSuffix(path, "/nodes/pve/status"):
			respond(`{"uptime":9000,"loadavg":["0.10","0.20","0.30"],"cpu":0.12,"iowait":0.01,"idle":0.8,"pveversion":"pve-manager/8.2.2",` +
				`"memory":{"total":16000,"used":6000,"free":10000},"rootfs":{"total":500000,"used":120000,"free":380000},"swap":{"total":2048,"used":0,"free":2048}}`)
		case strings.HasSuffix(path, "/nodes/pve/disks/list"):
			respond(`[{"id":"/dev/sda","model":"Samsung SSD","vendor":"Samsung","size":1000204886016,"rotational":0,"type":"SSD","health":"PASSED","rpm":0}]`)
		case strings.HasSuffix(path, "/nodes/pve/network"):
			respond(`[{"iface":"vmbr0","type":"bridge","active":1,"method":"static","mtu":1500,"address":"10.0.0.2","netmask":"255.255.255.0"}]`)
		case strings.HasSuffix(path, "/nodes/pve/storage"):
			respond(`[{"storage":"local","type":"dir","content":"backup,iso","active":1,"enabled":1,"total":1000,"used":400,"avail":600,"shared":0}]`)
		case strings.HasSuffix(path, "/nodes/pve/storage/local/content"):
			respond(`[{"volid":"local:backup/vzdump-qemu-100-2026_11_30.vma.zst","ctime":1764000000,"size":900,"content":"backup","format":"vma.zst"}]`)
		case strings.HasSuffix(path, "/nodes/pve/tasks"):
			respond(`[{"upid":"UPID:pve:0001:1764000000:backup:root@pam:","type":"backup","status":"OK","user":"root@pam","starttime":1764000000,"endtime":1764000100},` +
				`{"upid":"UPID:pve:0002:1764000200:replication:root@pam:","type":"replication","status":"ERROR","user":"root@pam","starttime":1764000200,"endtime":1764000300}]`)
		case strings.HasSuffix(path, "/nodes/pve/qemu"):
			respond(`[{"vmid":100,"name":"vm1","status":"running","cpus":2,"maxcpu":4,"cpu":0.25,"mem":512,"maxmem":2048,"disk":100,"maxdisk":4096,"uptime":500}]`)
		case strings.HasSuffix(path, "/nodes/pve/lxc"):
			respond(`[{"vmid":101,"name":"ct1","status":"running","cpus":1,"maxcpu":2,"cpu":0.1,"mem":256,"maxmem":1024,"disk":50,"maxdisk":2048,"uptime":400}]`)
		case strings.HasSuffix(path, "/qemu/100/status/current"):
			respond(`{"vmid":100,"name":"vm1","status":"running","pid":4242,"cpus":2,"cpu":0.25,"mem":512,"maxmem":2048,"disk":100,"maxdisk":4096,"netin":10,"netout":20,"diskread":30,"diskwrite":40,"uptime":500,"agent":1}`)
		case strings.HasSuffix(path, "/qemu/100/config"):
			respond(`{"name":"vm1","cores":"2","sockets":"1","memory":"2048","scsi0":"local-lvm:vm-100-disk-0,size=32G,backup=1",` +
				`"net0":"virtio=AA:BB:CC:DD:EE:FF,bridge=vmbr0,firewall=1,mtu=1500","cipassword":"` + fixtureQEMUSecret + `","sshkeys":"ssh-rsa AAA"}`)
		case strings.HasSuffix(path, "/qemu/100/snapshot"):
			respond(`[{"name":"before-upgrade","snaptime":1764000000,"vmstate":1}]`)
		case strings.HasSuffix(path, "/lxc/101/status/current"):
			respond(`{"vmid":101,"name":"ct1","status":"running","pid":4343,"cpus":1,"cpu":0.1,"mem":256,"maxmem":1024,"disk":50,"maxdisk":2048,"netin":5,"netout":6,"diskread":7,"diskwrite":8,"uptime":400,"agent":0}`)
		case strings.HasSuffix(path, "/lxc/101/config"):
			respond(`{"hostname":"ct1","cores":"1","memory":"1024","rootfs":"local-lvm:vm-101-rootfs,size=8G",` +
				`"net0":"name=eth0,bridge=vmbr0,ip=dhcp,firewall=0","password":"` + fixtureLXCSecret + `"}`)
		case strings.HasSuffix(path, "/lxc/101/snapshot"):
			respond(`[{"name":"clean","snaptime":1764001000,"vmstate":0}]`)
		case strings.HasSuffix(path, "/cluster/backup"):
			respond(`[{"id":"backup-100","type":"vzdump","vmid":"100","storage":"local","schedule":"daily 02:00","enabled":1,"mode":"snapshot"}]`)
		case strings.HasSuffix(path, "/cluster/ha/status/current"):
			respond(`[{"type":"service","sid":"vm:100","state":"started","status":"running","node":"pve","id":"vm:100"}]`)
		case strings.HasSuffix(path, "/cluster/ha/resources"):
			respond(`[{"sid":"vm:100","type":"vm","state":"started","max_relocate":1,"max_restart":2,"node":"pve"}]`)
		case strings.HasSuffix(path, "/cluster/firewall/rules"):
			respond(`[{"pos":0,"type":"in","action":"ACCEPT","source":"10.0.0.0/8","dest":"","enable":1,"comment":""}]`)
		case strings.HasSuffix(path, "/access/users"):
			respond(`[{"userid":"unit@pve","enable":1,"expiry":0,"keys":[]}]`)
		case strings.HasSuffix(path, "/access/roles"):
			respond(`{"PVEAdmin":{"privileges":{"Sys.Modify":1},"special":0,"propagate":1}}`)
		case strings.HasSuffix(path, "/access/acl"):
			respond(`[{"type":"user","ugid":"unit@pve","path":"/","propagate":1,"roles":["PVEAdmin"]}]`)
		case strings.HasSuffix(path, "/cluster/certificates"):
			respond(`[{"filename":"pve.pem","type":"x509","fingerprint":"AA:BB","notbefore":1700000000,"notafter":1800000000}]`)
		case strings.HasSuffix(path, "/cluster/acme/plugins"):
			respond(`[{"plugin":"acme","type":"standalone","disable":0}]`)
		case strings.HasSuffix(path, "/cluster/metrics/server"):
			respond(`{"prometheus":{"port":9221,"timeout":5,"disable":0}}`)
		case strings.HasSuffix(path, "/cluster/options"):
			respond(`{"emailfrom":"root@pve","http_proxy":"","maxworkers":4,"nextid":102}`)
		case strings.HasSuffix(path, "/cluster/subscription"):
			respond(`{"status":"Active","level":"Premium","next_due":1800000000,"last_check":1764000000,"key":"` + fixtureTokenSecret + `"}`)
		case strings.HasSuffix(path, "/cluster/replication"):
			respond(`[{"id":"repl-100-pve2","guest":"100","target":"pve2","schedule":"*/15 * * * *","disable":0,"type":"local"}]`)
		default:
			http.NotFound(w, r)
		}
	}
}

func testCollector(t *testing.T, handler http.HandlerFunc) *Collector {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cfg := config.Default()
	cfg.Endpoint = server.URL
	cfg.Retry = config.RetryConfig{MaxAttempts: 1, InitialBackoff: 1, MaxBackoff: 1}
	cfg.CacheTTL = 0
	cfg.HostName = "pve-node"
	cfg.Collectors.QEMUSnapshots = true
	cfg.Collectors.LXCSnapshots = true
	cfg.Collectors.StorageContent = true
	cfg.Collectors.MaxNodes = 10
	cfg.Collectors.MaxGuests = 10
	cfg.Collectors.BackupLookback = 0

	api, err := client.New(cfg, silentCollectorLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close() })
	return New(cfg, api, silentCollectorLogger())
}

func findObs(batch contract.Batch, entity, id string) *contract.Observation {
	for i := range batch.Observations {
		if batch.Observations[i].Entity == entity && batch.Observations[i].ID == id {
			return &batch.Observations[i]
		}
	}
	return nil
}

func metricFloat(t *testing.T, obs *contract.Observation, name string) float64 {
	t.Helper()
	if obs == nil {
		t.Fatal("observation is nil")
	}
	metric, ok := obs.Metrics[name]
	if !ok {
		t.Fatalf("metric %s is missing from %s/%s", name, obs.Entity, obs.ID)
	}
	value, ok := contract.Float(metric.Value)
	if !ok {
		t.Fatalf("metric %s is not numeric: %#v", name, metric.Value)
	}
	return value
}

func discoveryRows(batch contract.Batch, name string) []map[string]string {
	for _, discovery := range batch.Discoveries {
		if discovery.Name == name {
			return discovery.Data
		}
	}
	return nil
}

func TestCollectProducesCompleteValidBatch(t *testing.T) {
	coll := testCollector(t, mockAPI(t, ""))
	batch, err := coll.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect() error = %v", err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("invalid batch: %v", err)
	}
	if batch.Source != "otex-proxmox-ve" || batch.ContractVersion != "proxmox_ve.inventory.v1.0.0" {
		t.Fatalf("unexpected batch metadata: %s/%s", batch.Source, batch.ContractVersion)
	}

	cluster := findObs(batch, "cluster", "cluster")
	if cluster == nil || cluster.Status != "ok" {
		t.Fatalf("unexpected cluster observation: %#v", cluster)
	}
	if metricFloat(t, cluster, "api_available") != 1 || metricFloat(t, cluster, "collector_failures") != 0 {
		t.Fatal("availability or failure counters are wrong")
	}
	if metricFloat(t, cluster, "quorate") != 1 || metricFloat(t, cluster, "nodes_online") != 1 {
		t.Fatal("cluster status metrics are wrong")
	}
	if metricFloat(t, cluster, "acl_entries_total") != 1 || metricFloat(t, cluster, "acme_plugins_total") != 1 {
		t.Fatal("access or ACME metrics are wrong")
	}
	if metricFloat(t, cluster, "subscription_active") != 1 || metricFloat(t, cluster, "replication_jobs_total") != 1 {
		t.Fatal("subscription or replication metrics are wrong")
	}

	for _, check := range []struct{ entity, id string }{
		{"node", "pve"}, {"vm", "100"}, {"container", "101"},
		{"vm_disk", "100/scsi0"}, {"vm_interface", "100/net0"},
		{"container_disk", "101/rootfs"}, {"disk", "pve//dev/sda"},
		{"network", "pve/vmbr0"}, {"storage", "pve/local"},
		{"task", "UPID:pve:0002:1764000200:replication:root@pam:"},
		{"backup", "local:backup/vzdump-qemu-100-2026_11_30.vma.zst"},
		{"backup", "backup-100"}, {"ha_resource", "vm:100"},
		{"firewall_rule", "rule/0"}, {"user_metadata", "unit@pve"},
		{"role", "PVEAdmin"}, {"certificate", "pve.pem"}, {"metric_server", "prometheus"},
	} {
		if findObs(batch, check.entity, check.id) == nil {
			t.Errorf("observation %s/%s missing", check.entity, check.id)
		}
	}
	if got := metricFloat(t, findObs(batch, "vm", "100"), "memory_max_bytes"); got != 2048 {
		t.Fatalf("unexpected vm memory: %v", got)
	}
	if got := metricFloat(t, findObs(batch, "vm_disk", "100/scsi0"), "size_bytes"); got != 32*(1<<30) {
		t.Fatalf("unexpected disk size: %v", got)
	}
	if got := metricFloat(t, findObs(batch, "node", "pve"), "load_average_1m"); got != 0.1 {
		t.Fatalf("unexpected load average: %v", got)
	}

	for _, name := range []string{
		"vm", "container", "storage", "node_disk", "network", "task",
		"backup", "ha_resource", "firewall_rule", "node", "vm_interface",
		"vm_disk", "container_disk", "role", "certificate", "metric_server",
	} {
		if len(discoveryRows(batch, name)) == 0 {
			t.Errorf("discovery %q missing or empty", name)
		}
	}
	if len(batch.Logs) == 0 || len(batch.Traces) == 0 {
		t.Fatal("logs and traces must be emitted")
	}

	encoded, err := json.Marshal(batch)
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{fixtureQEMUSecret, fixtureLXCSecret, fixtureTokenSecret, "AA:BB"} {
		if strings.Contains(string(encoded), secret) {
			t.Fatalf("sensitive fixture value leaked into batch: %q", secret)
		}
	}
}

func TestCollectRecordsPartialFailure(t *testing.T) {
	coll := testCollector(t, mockAPI(t, "/cluster/ha/resources"))
	batch, err := coll.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect should tolerate partial failures: %v", err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("invalid degraded batch: %v", err)
	}
	cluster := findObs(batch, "cluster", "cluster")
	if cluster.Status != "degraded" {
		t.Fatalf("expected degraded cluster, got %q", cluster.Status)
	}
	if !strings.Contains(cluster.Error, "ha_resources") {
		t.Fatalf("expected ha_resources failure in cluster status, got %q", cluster.Error)
	}
	if metricFloat(t, cluster, "collector_failures") < 1 {
		t.Fatal("expected at least one collector failure")
	}
	if findObs(batch, "vm", "100") == nil {
		t.Fatal("other collectors must still produce data after a partial failure")
	}
}

func TestCollectAppliesNodeAndGuestFilters(t *testing.T) {
	coll := testCollector(t, mockAPI(t, ""))
	cfg := coll.cfg
	cfg.Filters.NodeExclude = "^pve$"
	cfg.Filters.GuestNameExclude = "^ct1$"
	filtered := New(cfg, coll.client, silentCollectorLogger())
	batch, err := filtered.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if findObs(batch, "node", "pve") != nil {
		t.Fatal("node filter was not applied")
	}
	for _, row := range discoveryRows(batch, "container") {
		if row["name"] == "ct1" {
			t.Fatal("guest filter was not applied")
		}
	}
}

func TestCollectDerivesNodeDiskID(t *testing.T) {
	if got := sanitizeSegment("Samsung SSD"); got != "samsung_ssd" {
		t.Fatalf("sanitizeSegment() = %q", got)
	}
	if got := parseSize("8G"); got != float64(8*(1<<30)) {
		t.Fatalf("parseSize(8G) = %v", got)
	}
	if got := parseSize("512M"); got != float64(512*(1<<20)) {
		t.Fatalf("parseSize(512M) = %v", got)
	}
}
