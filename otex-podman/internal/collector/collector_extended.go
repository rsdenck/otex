package collector

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rsdenck/otex/otex-podman/internal/contract"
)

var (
	secretPattern  = regexp.MustCompile(`(?i)(password|passwd|token|secret|api[_-]?key)\s*[=:]\s*\S+`)
	bearerPattern  = regexp.MustCompile(`(?i)(authorization\s*:\s*bearer\s+)\S+`)
	controlPattern = regexp.MustCompile(`[\x00-\x08\x0b\x0c\x0e-\x1f]`)
)

// collectVersion exports the complete /version document as low-cardinality
// host information.
func (c *Collector) collectVersion(ctx context.Context, batch *contract.Batch) error {
	var doc map[string]any
	if err := c.client.GetCachedJSON(ctx, "/version", &doc); err != nil {
		return err
	}
	host := findObservation(batch, "host", "host")
	for name, key := range map[string]string{
		"podman_build_version": "Version", "podman_api_version": "APIVersion",
		"podman_min_api_version": "MinAPIVersion", "podman_git_commit": "GitCommit",
		"podman_go_version": "GoVersion", "podman_build_time": "Built",
		"podman_os": "Os", "podman_arch": "Arch", "podman_kernel_version": "KernelVersion",
	} {
		setString(host, name, mapValue(doc, key))
	}
	setBool(host, "podman_experimental", "boolean", asBool(mapValue(doc, "Experimental")))
	return nil
}

// collectContainerStats exports the full per-container stats document that is
// not present in the aggregated /containers/stats summary.
func (c *Collector) collectContainerStats(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id, name := row["id"], row["name"]
		path := "/containers/" + url.PathEscape(id) + "/stats?stream=false"
		var raw any
		if err := c.client.GetJSON(ctx, path, &raw); err != nil {
			lastErr = err
			c.logger.Warn("container stats failed", "container_id", id, "error", err.Error())
			continue
		}
		obs := contract.NewObservation("container", id, name)
		for _, doc := range statsDocuments(raw) {
			cpu := nestedMap(doc, "CPUStats", "cpu_stats", "CPU")
			usage := nestedMap(cpu, "CPUUsage", "cpu_usage")
			throttling := nestedMap(cpu, "ThrottlingData", "throttling_data")
			setFloatFrom(&obs, "cpu_total_usage_ns", "nanoseconds", mapValue(usage, "TotalUsage", "total_usage"))
			setFloatFrom(&obs, "cpu_system_usage_ns", "nanoseconds", mapValue(cpu, "SystemCPUUsage", "system_cpu_usage"))
			setFloatFrom(&obs, "cpu_online_count", "count", mapValue(cpu, "OnlineCPUs", "online_cpus"))
			setFloatFrom(&obs, "cpu_throttling_periods", "count", mapValue(throttling, "Periods", "periods"))
			setFloatFrom(&obs, "cpu_throttled_periods", "count", mapValue(throttling, "ThrottledPeriods", "throttled_periods"))
			setFloatFrom(&obs, "cpu_throttled_time_ns", "nanoseconds", mapValue(throttling, "ThrottledTime", "throttled_time"))
			for index, value := range asArray(mapValue(usage, "PerCPUUsage", "percpu_usage")) {
				setFloat(&obs, fmt.Sprintf("cpu_core_%d_usage_ns", index), "nanoseconds", asFloat(value))
			}

			memory := nestedMap(doc, "MemoryStats", "memory_stats", "Memory")
			setFloatFrom(&obs, "memory_cache_bytes", "bytes", mapValue(memory, "Cache", "cache"))
			setFloatFrom(&obs, "memory_rss_bytes", "bytes", mapValue(memory, "RSS", "rss"))
			setFloatFrom(&obs, "memory_max_usage_bytes", "bytes", mapValue(memory, "MaxUsage", "max_usage"))
			setFloatFrom(&obs, "memory_swap_bytes", "bytes", mapValue(memory, "Swap", "swap"))
			setFloatFrom(&obs, "memory_failures", "count", mapValue(memory, "Failures", "failcnt", "failures"))

			pids := nestedMap(doc, "PidsStats", "pids_stats", "Pids")
			setFloatFrom(&obs, "pids_current", "count", mapValue(pids, "Current", "current"))

			network := nestedMap(doc, "NetworkStats", "network_stats", "Network")
			var rx, tx float64
			for ifaceName, rawIface := range network {
				iface := asMap(rawIface)
				r := asFloat(firstValue(iface, "RxBytes", "rx_bytes"))
				t := asFloat(firstValue(iface, "TxBytes", "tx_bytes"))
				rx += r
				tx += t
				netObs := contract.NewObservation("container_interface", id+"/"+ifaceName, ifaceName)
				netObs.SetLabel("container_id", id)
				setFloatFrom(&netObs, "rx_bytes_detailed", "bytes", firstValue(iface, "RxBytes", "rx_bytes"))
				setFloatFrom(&netObs, "tx_bytes_detailed", "bytes", firstValue(iface, "TxBytes", "tx_bytes"))
				setFloatFrom(&netObs, "rx_packets_detailed", "count", firstValue(iface, "RxPackets", "rx_packets"))
				setFloatFrom(&netObs, "tx_packets_detailed", "count", firstValue(iface, "TxPackets", "tx_packets"))
				batch.MergeObservation(netObs)
			}
			setFloat(&obs, "network_rx_bytes_detailed", "bytes", rx)
			setFloat(&obs, "network_tx_bytes_detailed", "bytes", tx)
		}
		batch.MergeObservation(obs)
	}
	return lastErr
}

// collectContainerLogs exports stdout/stderr as structured log records. Values
// that look like credentials are redacted before leaving the process.
func (c *Collector) collectContainerLogs(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	tail := c.cfg.Collectors.LogTail
	if tail < 0 {
		tail = 0
	}
	maxBytes := c.cfg.Collectors.LogMaxBytes
	if maxBytes < 1 {
		maxBytes = 1 << 20
	}
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id, name := row["id"], row["name"]
		path := fmt.Sprintf("/containers/%s/logs?stdout=true&stderr=true&tail=%d", url.PathEscape(id), tail)
		body, err := c.client.Get(ctx, path)
		if err != nil {
			lastErr = err
			c.logger.Warn("container logs failed", "container_id", id, "error", err.Error())
			continue
		}
		truncated := len(body) > maxBytes
		if truncated {
			body = body[:maxBytes]
		}
		lines := strings.Split(string(body), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(controlPattern.ReplaceAllString(line, ""))
			if line == "" {
				continue
			}
			if len(line) > 4096 {
				line = line[:4096] + "..."
			}
			severity, number := severityForLine(line)
			record := contract.NewLogRecord("container_log", id, severity, number, redactSecrets(line))
			record.SetAttribute("container_name", name)
			batch.AddLog(record)
		}
		if truncated {
			record := contract.NewLogRecord("container_log", id, "WARN", 13, "log output truncated by configured byte limit")
			record.SetAttribute("container_name", name)
			batch.AddLog(record)
		}
	}
	return lastErr
}

func (c *Collector) collectContainerTop(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var doc map[string]any
		path := "/containers/" + url.PathEscape(id) + "/top?ps_args=-eo%20pid,ppid,pcpu,pmem,etime,comm"
		if err := c.client.GetJSON(ctx, path, &doc); err != nil {
			lastErr = err
			continue
		}
		titles := asStringSlice(firstValue(doc, "ProcessTitles", "Titles", "titles"))
		count := c.collectProcesses(batch, "container_process", id, "container_id", id, titles, asArray(firstValue(doc, "Processes", "processes")), c.cfg.Collectors.TopPids)
		obs := contract.NewObservation("container", id, row["name"])
		setFloat(&obs, "top_processes", "count", float64(count))
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectContainerChanges(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	rowsOut := []map[string]string{}
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var items []map[string]any
		path := "/containers/" + url.PathEscape(id) + "/changes"
		if err := c.client.GetJSON(ctx, path, &items); err != nil {
			lastErr = err
			continue
		}
		counts := map[string]float64{"modified": 0, "added": 0, "deleted": 0}
		for _, item := range items {
			kind := changeKind(asFloat(mapValue(item, "Kind", "kind")))
			counts[kind]++
			rowsOut = append(rowsOut, map[string]string{
				"container_id": id, "kind": kind, "path_bucket": pathBucket(asString(mapValue(item, "Path", "path"))),
			})
		}
		obs := contract.NewObservation("container", id, row["name"])
		setFloat(&obs, "fs_changes_total", "count", float64(len(items)))
		setFloat(&obs, "fs_changes_modified", "count", counts["modified"])
		setFloat(&obs, "fs_changes_added", "count", counts["added"])
		setFloat(&obs, "fs_changes_deleted", "count", counts["deleted"])
		batch.MergeObservation(obs)
	}
	batch.AddDiscovery("container_fs_change", rowsOut)
	return lastErr
}

func (c *Collector) collectPodInspect(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var doc map[string]any
		if err := c.client.GetCachedJSON(ctx, "/pods/"+url.PathEscape(id)+"/json", &doc); err != nil {
			lastErr = err
			continue
		}
		obs := contract.NewObservation("pod", id, row["name"])
		setString(&obs, "cgroup_parent", mapValue(doc, "CGroupParent", "cgroup_parent"))
		setString(&obs, "runtime", mapValue(doc, "Runtime", "runtime"))
		setString(&obs, "hostname", mapValue(doc, "Hostname", "hostname"))
		setFloatFrom(&obs, "exit_code", "count", mapValue(doc, "ExitCode", "exit_code"))
		setFloatFrom(&obs, "infra_containers", "count", mapValue(doc, "Infracontainers", "InfraContainers", "infra_containers"))
		setFloat(&obs, "dns_servers", "count", float64(len(asArray(firstValue(doc, "DNSServers", "dns_servers")))))
		setFloat(&obs, "dns_searches", "count", float64(len(asArray(firstValue(doc, "DNSSearch", "dns_searches")))))
		setFloat(&obs, "networks_total", "count", float64(len(asMap(firstValue(doc, "Networks", "networks")))))
		setFloat(&obs, "mounts_total", "count", float64(len(asArray(firstValue(doc, "Mounts", "mounts")))))
		setFloat(&obs, "labels_total", "count", float64(len(asMap(firstValue(doc, "Labels", "labels")))))
		setFloat(&obs, "security_opts_total", "count", float64(len(asArray(firstValue(doc, "SecurityOpts", "security_opts")))))
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectPodStats(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/pods/stats?stream=false", &raw); err != nil {
		return err
	}
	for _, doc := range statsDocuments(raw) {
		id := asString(firstValue(doc, "PodID", "pod_id", "ID", "id"))
		if id == "" {
			continue
		}
		name := id
		for _, row := range rows {
			if row["id"] == id {
				name = row["name"]
				break
			}
		}
		obs := contract.NewObservation("pod", id, name)
		cpu := nestedMap(doc, "CPUStats", "cpu_stats", "CPU")
		usage := nestedMap(cpu, "CPUUsage", "cpu_usage")
		setFloatFrom(&obs, "cpu_total_usage_ns", "nanoseconds", mapValue(usage, "TotalUsage", "total_usage"))
		setFloatFrom(&obs, "cpu_system_usage_ns", "nanoseconds", mapValue(cpu, "SystemCPUUsage", "system_cpu_usage"))
		memory := nestedMap(doc, "MemoryStats", "memory_stats", "Memory")
		setFloatFrom(&obs, "memory_usage_bytes", "bytes", mapValue(memory, "Usage", "usage"))
		setFloatFrom(&obs, "memory_limit_bytes", "bytes", mapValue(memory, "Limit", "limit"))
		network := nestedMap(doc, "NetworkStats", "network_stats", "Network")
		var rx, tx float64
		for _, rawIface := range network {
			iface := asMap(rawIface)
			rx += asFloat(firstValue(iface, "RxBytes", "rx_bytes"))
			tx += asFloat(firstValue(iface, "TxBytes", "tx_bytes"))
		}
		setFloat(&obs, "network_rx_bytes", "bytes", rx)
		setFloat(&obs, "network_tx_bytes", "bytes", tx)
		batch.MergeObservation(obs)
	}
	return nil
}

func (c *Collector) collectPodTop(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var doc map[string]any
		path := "/pods/" + url.PathEscape(id) + "/top?ps_args=-eo%20pid,ppid,pcpu,pmem,etime,comm"
		if err := c.client.GetJSON(ctx, path, &doc); err != nil {
			lastErr = err
			continue
		}
		titles := asStringSlice(firstValue(doc, "ProcessTitles", "Titles", "titles"))
		count := c.collectProcesses(batch, "pod_process", id, "pod_id", id, titles, asArray(firstValue(doc, "Processes", "processes")), c.cfg.Collectors.TopPids)
		obs := contract.NewObservation("pod", id, row["name"])
		setFloat(&obs, "top_processes", "count", float64(count))
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectImageInspect(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var doc map[string]any
		if err := c.client.GetCachedJSON(ctx, "/images/"+url.PathEscape(id)+"/json", &doc); err != nil {
			lastErr = err
			continue
		}
		obs := contract.NewObservation("image", id, row["tag"])
		rootFS := nestedMap(doc, "RootFS", "rootfs")
		config := nestedMap(doc, "Config", "config")
		setString(&obs, "architecture", mapValue(doc, "Architecture", "architecture"))
		setString(&obs, "os", mapValue(doc, "Os", "os"))
		setString(&obs, "author", mapValue(doc, "Author", "author"))
		setFloatFrom(&obs, "layers_total", "count", func() any {
			layers := firstValue(rootFS, "Layers", "layers")
			if layers == nil {
				return nil
			}
			return float64(len(asArray(layers)))
		}())
		setFloat(&obs, "config_env_keys", "count", float64(len(asArray(firstValue(config, "Env", "env")))))
		setFloat(&obs, "exposed_ports", "count", float64(len(asMap(firstValue(config, "ExposedPorts", "exposed_ports")))))
		setFloat(&obs, "config_labels", "count", float64(len(asMap(firstValue(config, "Labels", "labels")))))
		setFloat(&obs, "entrypoint_total", "count", float64(len(asArray(firstValue(config, "Entrypoint", "Entrypoint")))))
		setFloat(&obs, "cmd_total", "count", float64(len(asArray(firstValue(config, "Cmd", "Cmd")))))
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectImageHistory(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var items []map[string]any
		if err := c.client.GetJSON(ctx, "/images/"+url.PathEscape(id)+"/history", &items); err != nil {
			lastErr = err
			continue
		}
		var nonEmpty, totalBytes float64
		for _, item := range items {
			if !asBool(mapValue(item, "EmptyLayer", "empty_layer")) {
				nonEmpty++
			}
			totalBytes += asFloat(mapValue(item, "Size", "size"))
		}
		obs := contract.NewObservation("image", id, row["tag"])
		setFloat(&obs, "history_layers", "count", float64(len(items)))
		setFloat(&obs, "history_non_empty_layers", "count", nonEmpty)
		setFloat(&obs, "history_layer_size_bytes", "bytes", totalBytes)
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectVolumeInspect(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		name := row["name"]
		var doc map[string]any
		if err := c.client.GetCachedJSON(ctx, "/volumes/"+url.PathEscape(name)+"/json", &doc); err != nil {
			lastErr = err
			continue
		}
		obs := contract.NewObservation("volume", name, name)
		setString(&obs, "mountpoint", mapValue(doc, "Mountpoint", "mountpoint"))
		setString(&obs, "status", mapValue(doc, "Status", "status"))
		setFloat(&obs, "options_total", "count", float64(len(asMap(firstValue(doc, "Options", "options")))))
		setFloat(&obs, "labels_total", "count", float64(len(asMap(firstValue(doc, "Labels", "labels")))))
		setFloat(&obs, "used_by_total", "count", float64(len(asArray(firstValue(doc, "UsedBy", "used_by")))))
		batch.MergeObservation(obs)
	}
	return lastErr
}

func (c *Collector) collectNetworkInspect(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	var lastErr error
	subnetRows := []map[string]string{}
	for _, row := range limitedRows(rows, c.cfg.Collectors.InspectMax) {
		id := row["id"]
		var doc map[string]any
		if err := c.client.GetCachedJSON(ctx, "/networks/"+url.PathEscape(id)+"/json", &doc); err != nil {
			lastErr = err
			continue
		}
		obs := contract.NewObservation("network", id, row["name"])
		setString(&obs, "driver", mapValue(doc, "Driver", "driver"))
		ipam := nestedMap(doc, "IPAMOptions", "ipam_options")
		setString(&obs, "ipam_driver", mapValue(ipam, "Driver", "driver"))
		setBool(&obs, "internal", "boolean", asBool(firstValue(doc, "Internal", "internal")))
		setBool(&obs, "ipv6_enabled", "boolean", asBool(firstValue(doc, "IPv6Enabled", "ipv6_enabled")))
		setBool(&obs, "dns_enabled", "boolean", asBool(firstValue(doc, "DNSEnabled", "dns_enabled")))
		setFloat(&obs, "options_total", "count", float64(len(asMap(firstValue(doc, "Options", "options")))))
		setFloat(&obs, "labels_total", "count", float64(len(asMap(firstValue(doc, "Labels", "labels")))))
		setFloat(&obs, "routes_total", "count", float64(len(asArray(firstValue(doc, "Routes", "routes")))))
		subnets := asArray(firstValue(doc, "Subnets", "subnets"))
		setFloat(&obs, "subnets_total", "count", float64(len(subnets)))
		for _, raw := range subnets {
			subnet := asMap(raw)
			cidr := asString(firstValue(subnet, "Subnet", "subnet"))
			if cidr == "" {
				continue
			}
			subnetRows = append(subnetRows, map[string]string{
				"network_id": id, "cidr": cidr, "gateway": asString(firstValue(subnet, "Gateway", "gateway")),
			})
		}
		batch.MergeObservation(obs)
	}
	batch.AddDiscovery("network_subnet", subnetRows)
	return lastErr
}

func (c *Collector) collectEvents(ctx context.Context, batch *contract.Batch) error {
	since := c.lastEventTime
	if since <= 0 {
		since = time.Now().Add(-time.Duration(c.cfg.Collectors.EventLookback) * time.Second).Unix()
	}
	path := fmt.Sprintf("/events?stream=false&since=%d", since)
	var raw any
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	events := asArray(firstValue(asMap(raw), "Events", "events"))
	if events == nil {
		events = asArray(raw)
	}
	counts := map[string]float64{}
	maxTime := c.lastEventTime
	rows := []map[string]string{}
	if len(events) > 200 {
		events = events[:200]
	}
	for index, rawEvent := range events {
		event := asMap(rawEvent)
		eventType := sanitizeSegment(asString(firstValue(event, "Type", "type")))
		action := sanitizeSegment(asString(firstValue(event, "Action", "action")))
		status := sanitizeSegment(asString(firstValue(event, "Status", "status")))
		if eventType == "" {
			eventType = "unknown"
		}
		if action == "" {
			action = "unknown"
		}
		key := eventType + "_" + action
		counts[key]++
		if timestamp := eventTime(firstValue(event, "Time", "Timestamp", "time")); timestamp > maxTime {
			maxTime = timestamp
		}
		rows = append(rows, map[string]string{"type": eventType, "action": action, "status": status})
		if index < 50 {
			severity, number := severityForLine(status + " " + action)
			record := contract.NewLogRecord("event", eventType+"/"+action, severity, number, fmt.Sprintf("%s %s %s", eventType, action, status))
			record.SetAttribute("podman_id", asString(firstValue(event, "ID", "id", "Name", "name")))
			batch.AddLog(record)
		}
	}
	if len(events) > 0 && maxTime > c.lastEventTime {
		c.lastEventTime = maxTime
	}
	obs := contract.NewObservation("event", "event", "")
	setFloat(&obs, "events_total", "count", float64(len(events)))
	for key, count := range counts {
		setFloat(&obs, "events_"+key, "count", count)
	}
	batch.MergeObservation(obs)
	batch.AddDiscovery("event", rows)
	return nil
}

func (c *Collector) collectSecrets(ctx context.Context, batch *contract.Batch) error {
	return c.collectNamedMetadata(ctx, batch, "/secrets/json", "secret")
}

func (c *Collector) collectConfigs(ctx context.Context, batch *contract.Batch) error {
	return c.collectNamedMetadata(ctx, batch, "/configs/json", "config")
}

func (c *Collector) collectNamedMetadata(ctx context.Context, batch *contract.Batch, path, entity string) error {
	var items []map[string]any
	if err := c.client.GetCachedJSON(ctx, path, &items); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, item := range items {
		name := asString(firstValue(item, "Name", "name"))
		if name == "" {
			continue
		}
		obs := contract.NewObservation(entity, name, name)
		setFloatFrom(&obs, "created_timestamp", "seconds", firstValue(item, "CreatedAt", "created_at", "Created"))
		setFloatFrom(&obs, "updated_timestamp", "seconds", firstValue(item, "UpdatedAt", "updated_at", "Updated"))
		setFloat(&obs, "labels_total", "count", float64(len(asMap(firstValue(item, "Labels", "labels")))))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"name": name, "entity": entity})
	}
	batch.AddDiscovery(entity, rows)
	return nil
}

func (c *Collector) collectProcesses(batch *contract.Batch, entity, parentID, parentLabel, parentValue string, titles []string, processes []any, limit int) int {
	if limit < 1 {
		limit = 10
	}
	if len(processes) > limit {
		processes = processes[:limit]
	}
	pids := columnIndex(titles, "pid", "PID")
	ppids := columnIndex(titles, "ppid", "PPID")
	cpus := columnIndex(titles, "pcpu", "%cpu", "%CPU", "cpu")
	mems := columnIndex(titles, "pmem", "%mem", "%MEM", "mem")
	elapsed := columnIndex(titles, "etime", "ELAPSED", "etime")
	command := columnIndex(titles, "comm", "COMMAND", "cmd")
	rows := []map[string]string{}
	for _, raw := range processes {
		columns := asStringSlice(raw)
		pid := columnValue(columns, pids)
		if pid == "" {
			continue
		}
		obs := contract.NewObservation(entity, parentID+"/"+pid, commandName(columnValue(columns, command)))
		obs.SetLabel(parentLabel, parentValue)
		setFloat(&obs, "cpu_percent", "percent", parseFloat(columnValue(columns, cpus)))
		setFloat(&obs, "memory_percent", "percent", parseFloat(columnValue(columns, mems)))
		setFloat(&obs, "parent_pid", "count", parseFloat(columnValue(columns, ppids)))
		setFloat(&obs, "elapsed_seconds", "seconds", parseElapsed(columnValue(columns, elapsed)))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{parentLabel: parentValue, "pid": pid})
	}
	batch.AddDiscovery(entity, rows)
	return len(rows)
}

func limitedRows(rows []map[string]string, limit int) []map[string]string {
	if limit < 1 || limit > len(rows) {
		return rows
	}
	return rows[:limit]
}

func statsDocuments(raw any) []map[string]any {
	if list := asArray(firstValue(asMap(raw), "Stats", "stats")); list != nil {
		out := make([]map[string]any, 0, len(list))
		for _, item := range list {
			out = append(out, asMap(item))
		}
		return out
	}
	if doc := asMap(raw); len(doc) > 0 {
		return []map[string]any{doc}
	}
	return nil
}

func mapValue(values map[string]any, keys ...string) any {
	for _, key := range keys {
		if value, ok := values[key]; ok {
			return value
		}
	}
	lower := make(map[string]any, len(values))
	for key, value := range values {
		lower[strings.ToLower(key)] = value
	}
	for _, key := range keys {
		if value, ok := lower[strings.ToLower(key)]; ok {
			return value
		}
	}
	return nil
}

func firstValue(values map[string]any, keys ...string) any { return mapValue(values, keys...) }

func nestedMap(values map[string]any, keys ...string) map[string]any {
	for _, key := range keys {
		if value := mapValue(values, key); value != nil {
			if converted := asMap(value); len(converted) > 0 {
				return converted
			}
		}
	}
	return map[string]any{}
}

func asStringSlice(value any) []string {
	switch values := value.(type) {
	case []string:
		return values
	case []any:
		out := make([]string, 0, len(values))
		for _, item := range values {
			out = append(out, asString(item))
		}
		return out
	default:
		return nil
	}
}

func columnIndex(titles []string, candidates ...string) int {
	for _, candidate := range candidates {
		for index, title := range titles {
			if strings.EqualFold(strings.TrimSpace(title), candidate) {
				return index
			}
		}
	}
	return -1
}

func columnValue(columns []string, index int) string {
	if index < 0 || index >= len(columns) {
		return ""
	}
	return strings.TrimSpace(columns[index])
}

func commandName(value string) string {
	value = strings.TrimSpace(value)
	if slash := strings.LastIndexAny(value, "/\\"); slash >= 0 {
		return value[slash+1:]
	}
	return value
}

func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}

func parseElapsed(value string) float64 {
	parts := strings.Split(strings.TrimSpace(value), ":")
	var seconds float64
	for _, part := range parts {
		parsed, err := strconv.ParseFloat(part, 64)
		if err != nil {
			return 0
		}
		seconds = seconds*60 + parsed
	}
	return seconds
}

func eventTime(value any) int64 {
	switch v := value.(type) {
	case float64:
		return int64(v)
	case int64:
		return v
	case string:
		if parsed, err := strconv.ParseInt(v, 10, 64); err == nil {
			return parsed
		}
		if parsed, err := time.Parse(time.RFC3339, v); err == nil {
			return parsed.Unix()
		}
	}
	return 0
}

func changeKind(value float64) string {
	switch int(value) {
	case 1:
		return "added"
	case 2:
		return "deleted"
	default:
		return "modified"
	}
}

func pathBucket(path string) string {
	trimmed := strings.Trim(strings.ReplaceAll(path, "\\", "/"), "/")
	if trimmed == "" {
		return "root"
	}
	parts := strings.Split(trimmed, "/")
	return sanitizeSegment(parts[0])
}

func sanitizeSegment(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	result := strings.Trim(b.String(), "_")
	if result == "" {
		return "unknown"
	}
	return result
}

func severityForLine(line string) (string, int) {
	upper := strings.ToUpper(line)
	switch {
	case strings.Contains(upper, "FATAL"), strings.Contains(upper, "PANIC"):
		return "FATAL", 17
	case strings.Contains(upper, "ERROR"), strings.Contains(upper, "ERR "):
		return "ERROR", 13
	case strings.Contains(upper, "WARN"):
		return "WARN", 9
	case strings.Contains(upper, "DEBUG"):
		return "DEBUG", 5
	default:
		return "INFO", 9
	}
}

func redactSecrets(line string) string {
	line = bearerPattern.ReplaceAllString(line, "${1}REDACTED")
	return secretPattern.ReplaceAllString(line, "$1=REDACTED")
}

func setFloatFrom(obs *contract.Observation, name, unit string, value any) {
	if value == nil {
		return
	}
	setFloat(obs, name, unit, asFloat(value))
}
