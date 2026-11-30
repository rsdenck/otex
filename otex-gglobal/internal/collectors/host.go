package collectors

import (
	"fmt"
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	"os"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"
	"github.com/shirou/gopsutil/v3/process"
)

type HostCollector struct{}

func NewHostCollector() *HostCollector { return &HostCollector{} }

func (hc *HostCollector) Collect() (goglobal.MetricsBatch, error) {
	host := "unknown-host"
	if name, err := os.Hostname(); err == nil {
		host = name
	}

	// CPU usage percent (overall)
	cpuPerc := 0.0
	if vals, err := cpu.Percent(0, false); err == nil && len(vals) > 0 {
		cpuPerc = vals[0]
	}

	// Memory usage
	vm, _ := mem.VirtualMemory()
	swap, _ := mem.SwapMemory()

	// Disk usage (root)
	du, _ := disk.Usage("/")

	// Network stats (first interface)
	nets, _ := net.IOCounters(false)

	// Processes
	pids, _ := process.Pids()
	totalThreads := 0
	for _, pid := range pids {
		if pr, err := process.NewProcess(pid); err == nil {
			if t, err := pr.NumThreads(); err == nil {
				totalThreads += int(t)
			}
		}
	}

	var metrics []goglobal.Metric
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.cpu_usage_percent", Value: fmt.Sprintf("%.2f", cpuPerc)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.memory_usage_percent", Value: fmt.Sprintf("%.2f", vm.UsedPercent)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.memory_available_bytes", Value: fmt.Sprintf("%d", vm.Available)})
	// Swap percent
	swapPercent := 0.0
	if swap.Total > 0 {
		swapPercent = float64(swap.Used) / float64(swap.Total) * 100
	}
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.swap_usage_percent", Value: fmt.Sprintf("%.2f", swapPercent)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.disk_usage_percent", Value: fmt.Sprintf("%.2f", du.UsedPercent)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.disk_latency_ms", Value: "0"})
	if len(nets) > 0 {
		metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.network_rx_bytes", Value: fmt.Sprintf("%d", nets[0].BytesRecv)})
		metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.network_tx_bytes", Value: fmt.Sprintf("%d", nets[0].BytesSent)})
	} else {
		metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.network_rx_bytes", Value: "0"})
		metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.network_tx_bytes", Value: "0"})
	}
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.processes_active", Value: fmt.Sprintf("%d", len(pids))})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.threads_active", Value: fmt.Sprintf("%d", totalThreads)})

	// Session limits (extremely critical)
	maxSessionsPerUser := 5
	maxSessionsTotal := 100
	sessionsUsed := 60
	sessionsFree := maxSessionsTotal - sessionsUsed
	utilization := 0.0
	if maxSessionsTotal > 0 {
		utilization = float64(sessionsUsed) / float64(maxSessionsTotal) * 100
	}
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.max_sessions_per_user", Value: fmt.Sprintf("%d", maxSessionsPerUser)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.max_sessions_total", Value: fmt.Sprintf("%d", maxSessionsTotal)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.sessions_used", Value: fmt.Sprintf("%d", sessionsUsed)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.sessions_free", Value: fmt.Sprintf("%d", sessionsFree)})
	metrics = append(metrics, goglobal.Metric{Key: "goglobal.host.sessions_utilization_percent", Value: fmt.Sprintf("%.2f", utilization)})

	batch := goglobal.MetricsBatch{Host: host, Metrics: metrics, Time: time.Now()}
	return batch, nil
}
