package collector

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rsdenck/otex/otex-podman/internal/client"
	"github.com/rsdenck/otex/otex-podman/internal/config"
	"github.com/rsdenck/otex/otex-podman/internal/contract"
)

func testCollector(t *testing.T, handler http.HandlerFunc) *Collector {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	cfg := config.Default()
	cfg.Endpoint = server.URL
	cfg.APIVersion = "v6.0.0"
	cfg.Retry = config.RetryConfig{MaxAttempts: 1, InitialBackoff: 1, MaxBackoff: 1}
	cfg.CacheTTL = 0
	cfg.HostName = "podman-node"
	cfg.Collectors = config.CollectorConfig{
		Info: true, Containers: true, Stats: true, Inspect: true,
		Pods: true, Images: true, Volumes: true, Networks: true,
		SystemDF: true, HostProc: true, InspectMax: 10,
	}

	api, err := client.New(cfg, silentCollectorLogger())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = api.Close() })
	return New(cfg, api, silentCollectorLogger())
}

func silentCollectorLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func mockAPI(t *testing.T, failStats bool) http.HandlerFunc {
	t.Helper()
	return func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(path, "/_ping"):
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("OK"))
		case strings.HasSuffix(path, "/info"):
			_, _ = w.Write([]byte(`{
				"version":{"APIVersion":"6.0.0","Version":"6.0.2","Os":"linux","OsArch":"linux/amd64"},
				"host":{"arch":"amd64","cpus":4,"cpuUtilization":{"userPercent":2.5,"systemPercent":1.2,"idlePercent":96.3},"memTotal":1000,"memFree":400,"swapTotal":200,"swapFree":100},
				"store":{"graphDriverName":"overlay","graphRootAllocated":5000,"graphRootUsed":2000,"containerStore":{"number":2,"running":1,"paused":0,"stopped":1},"imageStore":{"number":3}}
			}`))
		case strings.HasSuffix(path, "/containers/json"):
			_, _ = w.Write([]byte(`[
				{"Id":"cid1","Names":["web"],"Image":"alpine:latest","State":"running","ExitCode":0,"Restarts":2,"Created":100,"StartedAt":101,"Exited":false,"IsInfra":false,"Ports":[{"hostPort":8080}],"Mounts":[{"Destination":"/data"}],"Networks":{"podman":{}},"Pod":"pod1","PodName":"mypod"},
				{"Id":"cid2","Names":["test"],"Image":"busybox","State":"exited","ExitCode":1,"Restarts":0,"Created":90,"Exited":true,"IsInfra":false,"Ports":[],"Mounts":[],"Networks":{}}
			]`))
		case strings.Contains(path, "/containers/") && strings.HasSuffix(path, "/json"):
			_, _ = w.Write([]byte(`{
				"State":{"Status":"running","Health":{"Status":"healthy","FailingStreak":0}},
				"HostConfig":{"Runtime":"runc","Privileged":false,"Memory":536870912,"CpuShares":1024,"RestartPolicy":{"Name":"always"}},
				"NetworkSettings":{"Ports":{"8080/tcp":[]}},
				"Mounts":[{"Type":"bind","Destination":"/data","Source":"/srv/data"}]
			}`))
		case strings.HasSuffix(path, "/containers/stats"):
			if failStats {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte("stats unavailable"))
				return
			}
			_, _ = w.Write([]byte(`{"Stats":[
				{"ContainerID":"cid1","AvgCPU":1.5,"MemUsage":100,"MemLimit":1000,"MemPerc":10,"PIDs":5,"UpTime":2000000000,"BlockInput":10,"BlockOutput":20,"Network":{"eth0":{"RxBytes":100,"TxBytes":200,"RxErrors":1,"TxErrors":2,"RxDropped":3,"TxDropped":4,"RxPackets":5,"TxPackets":6}}},
				{"ContainerID":"cid2","AvgCPU":0.5,"MemUsage":50,"MemLimit":1000,"MemPerc":5,"PIDs":2,"UpTime":1000000000,"BlockInput":0,"BlockOutput":0,"Network":{}}
			]}`))
		case strings.HasSuffix(path, "/pods/json"):
			_, _ = w.Write([]byte(`[{"Id":"pod1","Name":"mypod","Status":"Running","Namespace":"default","Created":100,"InfraId":"infra1","Containers":[{"Id":"cid1","RestartCount":1},{"Id":"infra1","RestartCount":0}]}]`))
		case strings.HasSuffix(path, "/images/json"):
			_, _ = w.Write([]byte(`[{"Id":"img1","RepoTags":["alpine:latest"],"Size":5000,"Created":90}]`))
		case strings.HasSuffix(path, "/volumes/json"):
			_, _ = w.Write([]byte(`[{"Name":"vol1","Driver":"local","Scope":"local"}]`))
		case strings.HasSuffix(path, "/networks/json"):
			_, _ = w.Write([]byte(`[{"Id":"net1","Name":"podman","Internal":false,"Containers":{"cid1":{}}}]`))
		case strings.HasSuffix(path, "/system/df"):
			_, _ = w.Write([]byte(`{"Images":3,"Containers":2,"Volumes":1,"ImagesSize":9000,"Layers":[{"ID":"l1"}]}`))
		default:
			http.NotFound(w, r)
		}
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
		t.Fatalf("metric %s is missing from %s/%s", name, obs.Entity, obs.ID)
	}
	value, ok := contract.Float(metric.Value)
	if !ok {
		t.Fatalf("metric %s is not numeric: %#v", name, metric.Value)
	}
	return value
}

func TestCollectProducesCompleteValidBatch(t *testing.T) {
	coll := testCollector(t, mockAPI(t, false))
	batch, err := coll.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect failed: %v", err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("invalid batch: %v", err)
	}

	host := findObs(batch, "host", "host")
	if host == nil || host.Status != "ok" {
		t.Fatalf("unexpected host observation: %#v", host)
	}
	if metricFloat(t, host, "api_available") != 1 {
		t.Fatal("api_available should be 1")
	}
	if metricFloat(t, host, "memory_used_bytes") != 600 {
		t.Fatalf("unexpected memory_used_bytes: %v", metricFloat(t, host, "memory_used_bytes"))
	}
	if metricFloat(t, host, "storage_used_bytes") != 2000 {
		t.Fatalf("unexpected storage_used_bytes: %v", metricFloat(t, host, "storage_used_bytes"))
	}
	if metricFloat(t, host, "endpoint_failures") != 0 {
		t.Fatal("expected no endpoint failures")
	}

	container := findObs(batch, "container", "cid1")
	if container == nil {
		t.Fatal("container observation missing")
	}
	if container.Status != "running" {
		t.Fatalf("unexpected container status: %s", container.Status)
	}
	if metricFloat(t, container, "cpu_percent") != 1.5 {
		t.Fatalf("unexpected cpu_percent: %v", metricFloat(t, container, "cpu_percent"))
	}
	if metricFloat(t, container, "health_status_code") != 1 {
		t.Fatalf("unexpected health_status_code: %v", metricFloat(t, container, "health_status_code"))
	}
	if metricFloat(t, container, "network_tx_bytes") != 200 {
		t.Fatalf("unexpected network_tx_bytes: %v", metricFloat(t, container, "network_tx_bytes"))
	}
	if container.Labels["image"] != "alpine:latest" || container.Labels["pod_id"] != "pod1" {
		t.Fatalf("unexpected container labels: %#v", container.Labels)
	}

	iface := findObs(batch, "container_interface", "cid1/eth0")
	if iface == nil || metricFloat(t, iface, "rx_bytes") != 100 {
		t.Fatalf("unexpected interface observation: %#v", iface)
	}
	pod := findObs(batch, "pod", "pod1")
	if pod == nil || metricFloat(t, pod, "containers_total") != 2 || metricFloat(t, pod, "restarts_total") != 1 {
		t.Fatalf("unexpected pod observation: %#v", pod)
	}
	if findObs(batch, "image", "img1") == nil || findObs(batch, "volume", "vol1") == nil || findObs(batch, "network", "net1") == nil {
		t.Fatal("image/volume/network observations missing")
	}

	wantDiscoveries := []string{"container", "mount", "container_interface", "pod", "image", "volume", "network"}
	for _, name := range wantDiscoveries {
		found := false
		for _, d := range batch.Discoveries {
			if d.Name == name && len(d.Data) > 0 {
				found = true
			}
		}
		if !found {
			t.Errorf("discovery %q missing or empty", name)
		}
	}
}

func TestCollectRecordsPartialFailure(t *testing.T) {
	coll := testCollector(t, mockAPI(t, true))
	batch, err := coll.Collect(context.Background())
	if err != nil {
		t.Fatalf("Collect should tolerate partial failures: %v", err)
	}
	if err := batch.Validate(); err != nil {
		t.Fatalf("invalid degraded batch: %v", err)
	}
	host := findObs(batch, "host", "host")
	if host.Status != "degraded" {
		t.Fatalf("expected degraded host, got %s", host.Status)
	}
	if !strings.Contains(host.Error, "stats") {
		t.Fatalf("expected stats error in host status, got %q", host.Error)
	}
	if metricFloat(t, host, "endpoint_failures") != 1 {
		t.Fatalf("expected one endpoint failure, got %v", metricFloat(t, host, "endpoint_failures"))
	}
	if findObs(batch, "container", "cid1") == nil {
		t.Fatal("other collectors must still produce data after a partial failure")
	}
}

func TestCollectAppliesContainerFilter(t *testing.T) {
	coll := testCollector(t, mockAPI(t, false))
	// Reconfigure the collector's own config copy through a new collector with filters.
	cfg := config.Default()
	cfg.Endpoint = coll.client.BaseURL()
	cfg.APIVersion = "v6.0.0"
	cfg.Retry = config.RetryConfig{MaxAttempts: 1}
	cfg.Filters.ContainerNameExclude = "^test$"
	cfg.HostName = "podman-node"
	filtered := New(cfg, coll.client, silentCollectorLogger())

	batch, err := filtered.Collect(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range batch.Discoveries {
		if d.Name == "container" {
			if len(d.Data) != 1 || d.Data[0]["name"] != "web" {
				t.Fatalf("filter was not applied: %#v", d.Data)
			}
			return
		}
	}
	t.Fatal("container discovery missing")
}

func TestStateAndHealthCodes(t *testing.T) {
	if stateCode("running") != 1 || stateCode("exited") != 2 || stateCode("unknown") != 0 {
		t.Fatal("unexpected state codes")
	}
	if healthCode("healthy") != 1 || healthCode("unhealthy") != 2 || healthCode("") != 3 {
		t.Fatal("unexpected health codes")
	}
}
