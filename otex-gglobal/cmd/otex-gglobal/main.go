package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	collectors "github.com/rsdenck/otex/otex-gglobal/internal/collectors"
	goglobal "github.com/rsdenck/otex/otex-gglobal/internal/goglobal"
	zabbixsender "github.com/rsdenck/otex/otex-gglobal/internal/zabbix"
)

// initOTel is a placeholder for OpenTelemetry initialization.
// It is currently a no-op to keep the exporter compiling without OTEL dependencies.
func initOTel() {
}

func main() {
	// Initialize OpenTelemetry scaffolding (no-op metrics yet but ready for extension)
	initOTel()
	server := flag.String("server", "127.0.0.1", "Zabbix server address (host:port if needed)")
	host := flag.String("host", "", "Zabbix host name (default: OS hostname)")
	interval := flag.Int("interval", 60, "Metrics collection interval in seconds")
	dry := flag.Bool("dry-run", false, "Dry run: print metrics without sending to Zabbix")
	flag.Parse()

	// Resolve host name
	resolvedHost := *host
	if resolvedHost == "" {
		if name, err := os.Hostname(); err == nil {
			resolvedHost = name
		} else {
			resolvedHost = "unknown-host"
		}
	}

	sender := zabbixsender.NewSender(*server, resolvedHost)

	// Collectors
	hostCol := collectors.NewHostCollector()
	sessCol := collectors.NewSessionsCollector()
	licCol := collectors.NewLicensesCollector()
	appsCol := collectors.NewAppsCollector()
	procCol := collectors.NewProcessesCollector()
	userCol := collectors.NewUserSessionsCollector()
	appRuntimeCol := collectors.NewAppRuntimeCollector()
	memLimitsCol := collectors.NewMemoryLimitsCollector()
	netTelCol := collectors.NewNetworkTelemetryCollector()
	healthCol := collectors.NewHealthCollector()

	ticker := time.NewTicker(time.Duration(*interval) * time.Second)
	defer ticker.Stop()

	log.Printf("Starting goglobal exporter for host=%s -> server=%s every %ds", resolvedHost, *server, *interval)
	for {
		// Gather batches from each collector
		hostBatch, _ := hostCol.Collect()
		sessBatch, _ := sessCol.Collect()
		licBatch, _ := licCol.Collect()
		appsBatch, _ := appsCol.Collect()
		procBatch, _ := procCol.Collect()
		userBatch, _ := userCol.Collect()
		appRuntimeBatch, _ := appRuntimeCol.Collect()
		memLimitsBatch, _ := memLimitsCol.Collect()
		netTelBatch, _ := netTelCol.Collect()
		healthBatch, _ := healthCol.Collect()

		// Merge into a single batch
		batch := goglobal.MetricsBatch{Host: resolvedHost, Metrics: []goglobal.Metric{}}
		batch.Metrics = append(batch.Metrics, hostBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, sessBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, licBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, appsBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, procBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, userBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, appRuntimeBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, memLimitsBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, netTelBatch.Metrics...)
		batch.Metrics = append(batch.Metrics, healthBatch.Metrics...)

		if *dry {
			fmt.Printf("[Dry-Run] Metrics for host %s:\n", batch.Host)
			for _, m := range batch.Metrics {
				fmt.Printf("  %s = %s\n", m.Key, m.Value)
			}
		} else {
			if err := sender.Send(batch); err != nil {
				log.Printf("[WARN] failed to send batch: %v", err)
			}
		}

		<-ticker.C
	}
}
