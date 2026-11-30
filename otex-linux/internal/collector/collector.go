// Package collector turns Linux kernel interfaces into the versioned OTEX
// telemetry contract. It reads only files exposed by procfs/sysfs and never
// executes external programs.
package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/rsdenck/otex/otex-linux/internal/config"
	"github.com/rsdenck/otex/otex-linux/internal/contract"
)

// Collector coordinates all Linux collectors.
type Collector struct {
	cfg         config.Config
	logger      *slog.Logger
	procRoot    string
	sysRoot     string
	etcRoot     string
	runRoot     string
	prevCPU     cpuSnapshot
	prevCPUTime time.Time
}

type cpuSnapshot struct {
	total float64
	idle  float64
}

// New creates a collector rooted at the configured filesystem paths.
func New(cfg config.Config, logger *slog.Logger) *Collector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{
		cfg: cfg, logger: logger,
		procRoot: filepath.Clean(cfg.ProcRoot), sysRoot: filepath.Clean(cfg.SysRoot),
		etcRoot: filepath.Clean(cfg.EtcRoot), runRoot: filepath.Clean(cfg.RunRoot),
	}
}

// Collect runs every enabled collector and returns a validated batch. A failed
// collector is recorded as telemetry and does not discard other results.
func (c *Collector) Collect(ctx context.Context) (contract.Batch, error) {
	batch := contract.NewBatch()
	host := contract.NewObservation("host", "host", c.cfg.HostName)
	host.Status = "ok"
	batch.Observations = append(batch.Observations, host)

	var failures []string
	traceID := traceIDFor(c.cfg.HostName, batch.TimestampNS)
	run := func(name string, fn func() error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		start := time.Now()
		err := fn()
		batch.AddTrace(newSpan(traceID, name, start, time.Now(), err))
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", name, err))
			c.logger.Warn("linux collector failed", "collector", name, "error", err.Error())
		}
		return err
	}

	if c.cfg.Collectors.OS {
		_ = run("os", func() error { return c.collectOS(&batch) })
	}
	if c.cfg.Collectors.CPU {
		_ = run("cpu", func() error { return c.collectCPU(&batch) })
	}
	if c.cfg.Collectors.Memory {
		_ = run("memory", func() error { return c.collectMemory(&batch) })
	}
	if c.cfg.Collectors.Load {
		_ = run("load", func() error { return c.collectLoad(&batch) })
	}
	if c.cfg.Collectors.Processes {
		_ = run("processes", func() error { return c.collectProcesses(&batch) })
	}
	if c.cfg.Collectors.Network {
		_ = run("network", func() error { return c.collectNetwork(&batch) })
	}
	if c.cfg.Collectors.Block {
		_ = run("block", func() error { return c.collectBlock(&batch) })
	}
	if c.cfg.Collectors.Filesystems {
		_ = run("filesystems", func() error { return c.collectFilesystems(&batch) })
	}
	if c.cfg.Collectors.Cgroup {
		_ = run("cgroup", func() error { return c.collectCgroup(&batch) })
	}
	if c.cfg.Collectors.Systemd {
		_ = run("systemd", func() error { return c.collectSystemd(&batch) })
	}
	if c.cfg.Collectors.Security {
		_ = run("security", func() error { return c.collectSecurity(&batch) })
	}
	if c.cfg.Collectors.Entropy {
		_ = run("entropy", func() error { return c.collectEntropy(&batch) })
	}
	if c.cfg.Collectors.FileDescriptors {
		_ = run("file_descriptors", func() error { return c.collectFileDescriptors(&batch) })
	}

	hostObs := findObservation(&batch, "host", "host")
	hostObs.Set("collector_count", contract.TypeGauge, "count", float64(len(c.enabledCollectors())))
	hostObs.Set("collector_failures", contract.TypeGauge, "count", float64(len(failures)))
	if len(failures) > 0 {
		hostObs.Status = "degraded"
		hostObs.Error = strings.Join(failures, " | ")
	}
	for i := range batch.Observations {
		batch.Observations[i].SetLabel("context", c.cfg.HostName)
	}
	if err := batch.Validate(); err != nil {
		return batch, fmt.Errorf("generated invalid batch: %w", err)
	}
	return batch, nil
}

func (c *Collector) enabledCollectors() []string {
	cfg := c.cfg.Collectors
	all := map[string]bool{
		"os": cfg.OS, "cpu": cfg.CPU, "memory": cfg.Memory, "load": cfg.Load,
		"processes": cfg.Processes, "network": cfg.Network, "block": cfg.Block,
		"filesystems": cfg.Filesystems, "cgroup": cfg.Cgroup, "systemd": cfg.Systemd,
		"security": cfg.Security, "entropy": cfg.Entropy, "file_descriptors": cfg.FileDescriptors,
	}
	out := make([]string, 0, len(all))
	for name, enabled := range all {
		if enabled {
			out = append(out, name)
		}
	}
	return out
}

func traceIDFor(host string, timestamp int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", host, timestamp)))
	return hex.EncodeToString(sum[:16])
}

func newSpan(traceID, name string, start, end time.Time, err error) contract.TraceSpan {
	spanIDSum := sha256.Sum256([]byte(name))
	span := contract.NewTraceSpan(traceID, hex.EncodeToString(spanIDSum[:8]), "collect."+name, "INTERNAL", start, end)
	if err != nil {
		span.StatusCode = "STATUS_CODE_ERROR"
		span.StatusMessage = err.Error()
	}
	span.SetAttribute("collector", name)
	return span
}

func findObservation(batch *contract.Batch, entity, id string) *contract.Observation {
	for i := range batch.Observations {
		if batch.Observations[i].Entity == entity && batch.Observations[i].ID == id {
			return &batch.Observations[i]
		}
	}
	obs := contract.NewObservation(entity, id, "")
	batch.Observations = append(batch.Observations, obs)
	return &batch.Observations[len(batch.Observations)-1]
}
