package collector

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-podman/internal/client"
	"github.com/rsdenck/otex/otex-podman/internal/config"
)

func TestCollectExportsExtendedPodmanData(t *testing.T) {
	base := mockAPI(t, false)
	extended := func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(path, "/version"):
			_, _ = w.Write([]byte(`{"Version":"6.0.2","APIVersion":"6.0.0","GitCommit":"abc123","GoVersion":"go1.23","Os":"linux","Arch":"amd64","Experimental":false}`))
		case strings.HasSuffix(path, "/containers/cid1/stats"):
			_, _ = w.Write([]byte(`{"CPUStats":{"CPUUsage":{"TotalUsage":12345,"OnlineCPUs":4,"PerCPUUsage":[100,200]},"SystemCPUUsage":99999,"ThrottlingData":{"Periods":10,"ThrottledPeriods":2,"ThrottledTime":500}},"MemoryStats":{"Usage":100,"MaxUsage":1000,"RSS":80,"Cache":20,"Swap":0,"Failures":1},"PidsStats":{"Current":7},"NetworkStats":{"eth0":{"rx_bytes":111,"tx_bytes":222,"rx_packets":3}}}`))
		case strings.HasSuffix(path, "/containers/cid1/logs"):
			_, _ = w.Write([]byte("INFO container started\nERROR password=supersecret token=abcdef\n"))
		case strings.HasSuffix(path, "/containers/cid1/top"):
			_, _ = w.Write([]byte(`{"ProcessTitles":["PID","PPID","%CPU","%MEM","ETIME","COMM"],"Processes":[["101","1","2.5","1.2","00:01:30","nginx"],["102","101","0.5","0.2","00:00:10","worker"]]}`))
		case strings.HasSuffix(path, "/containers/cid1/changes"):
			_, _ = w.Write([]byte(`[{"Path":"/etc/hosts","Kind":0},{"Path":"/var/log/app.log","Kind":1},{"Path":"/tmp/old","Kind":2}]`))
		case strings.HasSuffix(path, "/pods/pod1/json"):
			_, _ = w.Write([]byte(`{"Name":"mypod","CGroupParent":"machine.slice","Runtime":"runc","Hostname":"pod1","ExitCode":0,"DNSServers":["10.0.0.1"],"DNSSearch":["example.com"],"Networks":{"podman":{}},"Mounts":[],"Labels":{"app":"web"},"SecurityOpts":[]}`))
		case strings.HasSuffix(path, "/pods/stats"):
			_, _ = w.Write([]byte(`{"Stats":[{"PodID":"pod1","CPUStats":{"CPUUsage":{"TotalUsage":2222}},"MemoryStats":{"Usage":300,"Limit":1000},"NetworkStats":{"eth0":{"RxBytes":10,"TxBytes":20}}}]}`))
		case strings.HasSuffix(path, "/pods/pod1/top"):
			_, _ = w.Write([]byte(`{"ProcessTitles":["PID","PPID","%CPU","%MEM","ETIME","COMM"],"Processes":[["201","1","1.0","0.5","00:00:05","infra"]]}`))
		case strings.HasSuffix(path, "/images/img1/json"):
			_, _ = w.Write([]byte(`{"Architecture":"amd64","Os":"linux","Author":"team","RootFS":{"Layers":["l1","l2"]},"Config":{"Env":["A=1","B=2"],"ExposedPorts":{"80/tcp":{}},"Labels":{"team":"core"},"Entrypoint":["/bin/sh"],"Cmd":[]}}`))
		case strings.HasSuffix(path, "/images/img1/history"):
			_, _ = w.Write([]byte(`[{"Size":100,"EmptyLayer":false},{"Size":0,"EmptyLayer":true}]`))
		case strings.HasSuffix(path, "/volumes/vol1/json"):
			_, _ = w.Write([]byte(`{"Name":"vol1","Mountpoint":"/var/lib/containers/vol1","Status":{},"Options":{"device":"tmpfs"},"Labels":{"tier":"fast"},"UsedBy":["cid1"]}`))
		case strings.HasSuffix(path, "/networks/net1/json"):
			_, _ = w.Write([]byte(`{"Name":"podman","Driver":"bridge","Internal":false,"IPv6Enabled":true,"DNSEnabled":true,"IPAMOptions":{"Driver":"host-local"},"Options":{"mtu":"1500"},"Labels":{},"Routes":[],"Subnets":[{"Subnet":"10.89.0.0/24","Gateway":"10.89.0.1"}]}`))
		case strings.HasSuffix(path, "/events"):
			_, _ = w.Write([]byte(`[{"Type":"container","Action":"start","Status":"running","ID":"cid1","Time":1700000000},{"Type":"image","Action":"pull","Status":"complete","ID":"img1","Time":1700000001}]`))
		case strings.HasSuffix(path, "/secrets/json"):
			_, _ = w.Write([]byte(`[{"Name":"db_password","CreatedAt":1700000000,"Labels":{"env":"prod"}}]`))
		case strings.HasSuffix(path, "/configs/json"):
			_, _ = w.Write([]byte(`[{"Name":"app_config","UpdatedAt":1700000002,"Labels":{}}]`))
		default:
			base(w, r)
		}
	}

	server := httptest.NewServer(http.HandlerFunc(extended))
	t.Cleanup(server.Close)
	cfg := config.Default()
	cfg.Endpoint = server.URL
	cfg.APIVersion = "v6.0.0"
	cfg.Retry = config.RetryConfig{MaxAttempts: 1, InitialBackoff: 1, MaxBackoff: 1}
	cfg.CacheTTL = 0
	cfg.HostName = "podman-node"
	cfg.Collectors = config.CollectorConfig{
		Info: true, Version: true, Containers: true, Stats: true, Inspect: true,
		ContainerStats: true, ContainerLogs: true, ContainerTop: true, ContainerChanges: true,
		Pods: true, PodInspect: true, PodStats: true, PodTop: true,
		Images: true, ImageInspect: true, ImageHistory: true,
		Volumes: true, VolumeInspect: true,
		Networks: true, NetworkInspect: true,
		SystemDF: true, Events: true, Secrets: true, Configs: true, HostProc: true,
		InspectMax: 10, LogTail: 100, LogMaxBytes: 1 << 20, TopPids: 10, EventLookback: 300,
	}
	api, err := client.New(cfg, silentCollectorLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close() })
	coll := New(cfg, api, silentCollectorLogger())

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	batch, err := coll.Collect(ctx)
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("invalid batch: %v", err)
	}
	if len(batch.Traces) < 20 {
		t.Fatalf("expected instrumentation spans for all collectors, got %d", len(batch.Traces))
	}

	container := findObs(batch, "container", "cid1")
	if metricFloat(t, container, "cpu_total_usage_ns") != 12345 || metricFloat(t, container, "pids_current") != 7 {
		t.Fatal("detailed container stats were not exported")
	}
	if metricFloat(t, container, "fs_changes_total") != 3 || metricFloat(t, container, "top_processes") != 2 {
		t.Fatal("container changes/top were not exported")
	}
	if metricFloat(t, findObs(batch, "container_interface", "cid1/eth0"), "rx_bytes_detailed") != 111 {
		t.Fatal("detailed interface stats were not exported")
	}
	if proc := findObs(batch, "container_process", "cid1/101"); proc == nil || metricFloat(t, proc, "cpu_percent") != 2.5 {
		t.Fatal("container process telemetry missing")
	}

	if len(batch.Logs) == 0 {
		t.Fatal("container logs were not exported")
	}
	foundRedaction := false
	for _, record := range batch.Logs {
		if strings.Contains(record.Body, "password=REDACTED") && !strings.Contains(record.Body, "supersecret") {
			foundRedaction = true
		}
	}
	if !foundRedaction {
		t.Fatalf("log credentials were not redacted: %#v", batch.Logs)
	}

	pod := findObs(batch, "pod", "pod1")
	if metricFloat(t, pod, "dns_servers") != 1 || metricFloat(t, pod, "top_processes") != 1 || metricFloat(t, pod, "cpu_total_usage_ns") != 2222 {
		t.Fatal("extended pod telemetry missing")
	}
	image := findObs(batch, "image", "img1")
	if metricFloat(t, image, "layers_total") != 2 || metricFloat(t, image, "config_env_keys") != 2 || metricFloat(t, image, "history_non_empty_layers") != 1 {
		t.Fatal("extended image telemetry missing")
	}
	if metricFloat(t, findObs(batch, "network", "net1"), "ipv6_enabled") != 1 {
		t.Fatal("network inspect telemetry missing")
	}
	if metricFloat(t, findObs(batch, "event", "event"), "events_total") != 2 {
		t.Fatal("event telemetry missing")
	}
	if findObs(batch, "secret", "db_password") == nil || findObs(batch, "config", "app_config") == nil {
		t.Fatal("secret/config metadata missing")
	}

	wantDiscoveries := []string{"container_fs_change", "container_process", "network_subnet", "event", "secret", "config"}
	for _, name := range wantDiscoveries {
		found := false
		for _, discovery := range batch.Discoveries {
			if discovery.Name == name && len(discovery.Data) > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("discovery %q missing or empty", name)
		}
	}
}
