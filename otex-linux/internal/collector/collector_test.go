package collector

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-linux/internal/config"
	"github.com/rsdenck/otex/otex-linux/internal/contract"
)

func fixtureCollector(t *testing.T) (*Collector, string) {
	t.Helper()
	root := t.TempDir()
	proc, sys, etc, run := filepath.Join(root, "proc"), filepath.Join(root, "sys"), filepath.Join(root, "etc"), filepath.Join(root, "run")
	writeFixture(t, filepath.Join(etc, "os-release"), `ID="rhel"\nID_LIKE="fedora"\nPRETTY_NAME="Red Hat Enterprise Linux 9"\nNAME="Red Hat Enterprise Linux"\nVERSION_ID="9.4"\nVERSION_CODENAME="Plow"\nHOME_URL="https://www.redhat.com/"\nDOCUMENTATION_URL="https://docs.redhat.com/"\n`)
	writeFixture(t, filepath.Join(etc, "redhat-release"), "Red Hat Enterprise Linux release 9.4 (Plow)\n")
	writeFixture(t, filepath.Join(proc, "stat"), "cpu  100 5 50 800 10 1 2 0 0 0\ncpu0 50 2 25 400 5 0 1 0 0 0\nintr 10 1\nbtime 1700000000\n")
	writeFixture(t, filepath.Join(proc, "meminfo"), "MemTotal:        1000 kB\nMemFree:          100 kB\nMemAvailable:      50 kB\nBuffers:           10 kB\nCached:            20 kB\nSwapTotal:        200 kB\nSwapFree:          50 kB\nSReclaimable:      5 kB\nShmem:             1 kB\nDirty:             0 kB\nWriteback:         0 kB\n")
	writeFixture(t, filepath.Join(proc, "loadavg"), "0.50 0.40 0.30 2/200 4242\n")
	writeFixture(t, filepath.Join(proc, "uptime"), "12345.67 98765.43\n")
	writeFixture(t, filepath.Join(proc, "sys", "kernel", "osrelease"), "5.14.0-427.el9.x86_64\n")
	writeFixture(t, filepath.Join(proc, "sys", "kernel", "random", "entropy_avail"), "2048\n")
	writeFixture(t, filepath.Join(proc, "sys", "kernel", "random", "poolsize"), "4096\n")
	writeFixture(t, filepath.Join(proc, "sys", "fs", "file-nr"), "512 0 1048576\n")
	writeFixture(t, filepath.Join(proc, "1", "stat"), "1 (systemd) S 0 0 0 0 -1 0 0 0 0 50 20 0 0 20 0 2 0 100 100000000 1048576 256 0\n")
	writeFixture(t, filepath.Join(proc, "1", "status"), "Name:\tsystemd\nUid:\t0\t0\t0\t0\n")
	writeFixture(t, filepath.Join(proc, "42", "stat"), "42 (worker) R 1 0 0 0 -1 0 0 0 0 10 5 0 0 20 0 1 0 50 90000000 524288 8192 0\n")
	writeFixture(t, filepath.Join(proc, "42", "status"), "Name:\tworker\nUid:\t1000\t1000\t1000\t1000\n")
	writeFixture(t, filepath.Join(proc, "net", "dev"), "Inter-|   Receive                                                |  Transmit\n face |bytes    packets errs drop fifo frame compressed multicast|bytes    packets errs drop fifo colls carrier compressed\n  eth0: 1000 10 1 2 0 0 0 0 2000 20 3 4 0 0 0 0\n    lo: 100 2 0 0 0 0 0 0 100 2 0 0 0 0 0 0\n")
	writeFixture(t, filepath.Join(proc, "diskstats"), "   8       0 sda 100 10 2000 50 80 5 1600 40 0 90 100 0 0 0 0\n")
	writeFixture(t, filepath.Join(proc, "mounts"), fmt.Sprintf("%s %s xfs rw,relatime 0 0\nproc /proc proc rw 0 0\n", root, root))
	for metric, value := range map[string]string{
		"rx_bytes": "1000", "tx_bytes": "2000", "rx_packets": "10", "tx_packets": "20",
		"rx_errors": "1", "tx_errors": "3", "rx_dropped": "2", "tx_dropped": "4",
		"rx_compressed": "0", "tx_compressed": "0", "rx_frame_errors": "0", "tx_carrier_errors": "0", "collisions": "0",
		"operstate": "up",
	} {
		name := metric
		if metric == "operstate" {
			writeFixture(t, filepath.Join(sys, "class", "net", "eth0", "operstate"), value+"\n")
			continue
		}
		writeFixture(t, filepath.Join(sys, "class", "net", "eth0", "statistics", name), value+"\n")
	}
	writeFixture(t, filepath.Join(sys, "block", "sda", "queue", "rotational"), "0\n")
	writeFixture(t, filepath.Join(sys, "block", "sda", "device", "model"), "Virtual Disk\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "cpu.stat"), "usage_usec 12345\nuser_usec 8000\nsystem_usec 4345\nnr_periods 100\nnr_throttled 2\nthrottled_usec 500\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "cpu.max"), "50000 100000\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "memory.current"), "900\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "memory.max"), "1000\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "pids.current"), "42\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "pids.max"), "512\n")
	writeFixture(t, filepath.Join(sys, "fs", "cgroup", "io.stat"), "8:0 rbytes=1000 wbytes=2000 rios=10 wios=20\n")
	writeFixture(t, filepath.Join(sys, "fs", "selinux", "enforce"), "1\n")
	for name, value := range map[string]string{"product_name": "RHEL Virtual Machine", "sys_vendor": "Red Hat", "bios_version": "1.2.3"} {
		writeFixture(t, filepath.Join(sys, "class", "dmi", "id", name), value+"\n")
	}
	writeFixture(t, filepath.Join(etc, "systemd", "system", "sshd.service"), "[Unit]\n")
	writeFixture(t, filepath.Join(run, "system", "system", "transient.timer"), "[Timer]\n")

	cfg := config.Default()
	cfg.HostName = "rhel-node"
	cfg.ProcRoot, cfg.SysRoot, cfg.EtcRoot, cfg.RunRoot = proc, sys, etc, run
	cfg.Limits.Processes = 10
	cfg.Limits.Interfaces = 10
	cfg.Limits.Mounts = 10
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	return New(cfg, logger), root
}

func writeFixture(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	content = strings.ReplaceAll(content, `\n`, "\n")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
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
		keys := make([]string, 0, len(obs.Metrics))
		for key := range obs.Metrics {
			keys = append(keys, key)
		}
		t.Fatalf("metric %s missing from %s/%s; have %v", name, obs.Entity, obs.ID, keys)
	}
	value, ok := contract.Float(metric.Value)
	if !ok {
		t.Fatalf("metric %s is not numeric: %#v", name, metric.Value)
	}
	return value
}

func TestCollectLinuxTelemetry(t *testing.T) {
	coll, root := fixtureCollector(t)
	ctx := context.Background()

	first, err := coll.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	writeFixture(t, filepath.Join(root, "proc", "stat"), "cpu  110 5 55 810 10 1 2 0 0 0\ncpu0 55 2 27 405 5 0 1 0 0 0\nintr 10 1\nbtime 1700000000\n")
	second, err := coll.Collect(ctx)
	if err != nil {
		t.Fatalf("second Collect failed: %v", err)
	}
	for _, batch := range []contract.Batch{first, second} {
		if err := batch.Validate(); err != nil {
			t.Fatalf("invalid batch: %v", err)
		}
	}
	if len(second.Traces) < 13 {
		t.Fatalf("expected one span per collector, got %d", len(second.Traces))
	}

	host := findObs(second, "host", "host")
	if host == nil || host.Status != "ok" {
		t.Fatalf("unexpected host: %#v", host)
	}
	for name, want := range map[string]float64{
		"uptime_seconds": 12345.67, "boot_time_seconds": 1700000000,
		"cpu_user_jiffies": 110, "cpu_total_jiffies": 993,
		"memory_mem_total_bytes": 1024000, "memory_mem_available_bytes": 51200,
		"memory_used_bytes": 972800, "load_average_1m": 0.5,
		"entropy_available_bits": 2048, "fd_max": 1048576,
		"selinux_enforcing": 1, "systemd_running": 1, "systemd_units_total": 2,
	} {
		if got := metricFloat(t, host, name); got != want {
			t.Errorf("host metric %s = %v, want %v", name, got, want)
		}
	}
	if metricFloat(t, host, "cpu_busy_percent") < 0 || metricFloat(t, host, "cpu_busy_percent") > 100 {
		t.Fatal("CPU delta percentage was not computed")
	}
	if host.Metrics["os_id"].Value != "rhel" || host.Metrics["kernel_version"].Value != "5.14.0-427.el9.x86_64" {
		t.Fatal("OS metadata missing")
	}

	if process := findObs(second, "process", "42"); process == nil || metricFloat(t, process, "rss_bytes") != 8192*4096 {
		t.Fatal("process telemetry missing")
	}
	if iface := findObs(second, "interface", "eth0"); iface == nil || metricFloat(t, iface, "rx_bytes") != 1000 {
		t.Fatal("network telemetry missing")
	}
	if device := findObs(second, "block_device", "sda"); device == nil || metricFloat(t, device, "reads") != 100 {
		t.Fatal("block telemetry missing")
	}
	if fs := findObs(second, "filesystem", root); fs == nil || fs.Metrics["total_bytes"].Value == nil {
		t.Fatal("filesystem telemetry missing")
	}
	if cgroup := findObs(second, "cgroup", "root"); cgroup == nil || metricFloat(t, cgroup, "cpu_usage_microseconds") != 12345 {
		t.Fatal("cgroup telemetry missing")
	}
	if ioDevice := findObs(second, "cgroup_io_device", "8:0"); ioDevice == nil || metricFloat(t, ioDevice, "write_bytes") != 2000 {
		t.Fatal("cgroup IO telemetry missing")
	}
	if host.Error != "" {
		t.Fatalf("unexpected host error: %s", host.Error)
	}

	wantDiscoveries := []string{"process", "interface", "block_device", "filesystem", "cgroup_io_device", "systemd_unit"}
	for _, name := range wantDiscoveries {
		found := false
		for _, discovery := range second.Discoveries {
			if discovery.Name == name && len(discovery.Data) > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("discovery %q missing or empty", name)
		}
	}

	foundMemoryWarning := false
	for _, record := range second.Logs {
		if strings.Contains(record.Body, "available memory") {
			foundMemoryWarning = true
		}
	}
	if !foundMemoryWarning {
		t.Fatal("expected a structured log for low available memory")
	}
}
