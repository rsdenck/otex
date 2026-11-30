// Package collector turns Proxmox VE API responses into the versioned OTEX
// data contract. Every endpoint is independent: a partial failure is recorded
// as telemetry and never discards data already collected from other endpoints.
package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/config"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/contract"
)

// Collector coordinates all Proxmox VE collectors.
type Collector struct {
	client   *client.Client
	cfg      config.Config
	logger   *slog.Logger
	hostName string
}

// New creates a collector.
func New(cfg config.Config, api *client.Client, logger *slog.Logger) *Collector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{client: api, cfg: cfg, logger: logger, hostName: cfg.HostName}
}

// Collect runs every enabled collector and returns a validated batch. Each
// collector emits an instrumentation span; failures are degraded, not fatal.
func (c *Collector) Collect(ctx context.Context) (contract.Batch, error) {
	batch := contract.NewBatch()
	cluster := contract.NewObservation("cluster", "cluster", c.hostName)
	batch.Observations = append(batch.Observations, cluster)

	var failures []string
	addFailure := func(name string, err error) {
		if err == nil {
			return
		}
		failures = append(failures, fmt.Sprintf("%s: %s", name, safeError(err)))
		c.logger.Warn("collector failed", "collector", name, "error", safeError(err))
	}

	traceID := traceIDFor(c.hostName, batch.TimestampNS)
	run := func(name string, fn func() error) error {
		start := time.Now()
		err := fn()
		batch.AddTrace(newSpan(traceID, name, start, time.Now(), err))
		addFailure(name, err)
		return err
	}

	var versionErr error
	_ = run("version", func() error {
		var raw any
		if err := c.client.GetJSON(ctx, "/version", &raw); err != nil {
			versionErr = err
			return err
		}
		if c.cfg.Collectors.Version {
			c.collectVersion(&batch, raw)
		}
		return nil
	})

	if c.cfg.Collectors.ClusterStatus {
		_ = run("cluster_status", func() error { return c.collectClusterStatus(ctx, &batch) })
	}
	if c.cfg.Collectors.ClusterResources {
		_ = run("cluster_resources", func() error { return c.collectClusterResources(ctx, &batch) })
	}

	var nodeRows []map[string]string
	if c.cfg.Collectors.Nodes {
		_ = run("nodes", func() error {
			var err error
			nodeRows, err = c.collectNodes(ctx, &batch)
			return err
		})
	}

	limitedNodes := limitedRows(nodeRows, c.cfg.Collectors.MaxNodes)
	var allGuestRows []map[string]string
	for _, nodeRow := range limitedNodes {
		node := nodeRow["node"]
		if node == "" {
			continue
		}
		suffix := "/" + url.PathEscape(node)
		if c.cfg.Collectors.NodeStatus {
			_ = run("node_status"+suffix, func() error { return c.collectNodeStatus(ctx, &batch, node) })
		}
		if c.cfg.Collectors.NodeDisks {
			_ = run("node_disks"+suffix, func() error { return c.collectNodeDisks(ctx, &batch, node) })
		}
		if c.cfg.Collectors.NodeNetwork {
			_ = run("node_network"+suffix, func() error { return c.collectNodeNetwork(ctx, &batch, node) })
		}
		if c.cfg.Collectors.NodeStorage {
			_ = run("node_storage"+suffix, func() error { return c.collectNodeStorage(ctx, &batch, node) })
		}
		if c.cfg.Collectors.Tasks {
			_ = run("tasks"+suffix, func() error { return c.collectTasks(ctx, &batch, node) })
		}

		var guestRows []map[string]string
		if c.cfg.Collectors.QEMU {
			_ = run("qemu"+suffix, func() error {
				rows, err := c.collectGuestList(ctx, &batch, node, "qemu")
				guestRows = append(guestRows, rows...)
				return err
			})
		}
		if c.cfg.Collectors.LXC {
			_ = run("lxc"+suffix, func() error {
				rows, err := c.collectGuestList(ctx, &batch, node, "lxc")
				guestRows = append(guestRows, rows...)
				return err
			})
		}
		for _, guest := range limitedRows(guestRows, c.cfg.Collectors.MaxGuests) {
			c.collectGuestDetails(ctx, &batch, run, guest)
		}
		allGuestRows = append(allGuestRows, guestRows...)
	}
	if len(allGuestRows) > 0 {
		batch.AddDiscovery("vm", filterRows(allGuestRows, "kind", "qemu"))
		batch.AddDiscovery("container", filterRows(allGuestRows, "kind", "lxc"))
	}

	if c.cfg.Collectors.StorageContent {
		_ = run("storage_content", func() error { return c.collectStorageContent(ctx, &batch, limitedNodes) })
	}
	if c.cfg.Collectors.Backups {
		_ = run("backups", func() error { return c.collectBackups(ctx, &batch) })
	}
	if c.cfg.Collectors.HA {
		_ = run("ha_status", func() error { return c.collectHAStatus(ctx, &batch) })
		_ = run("ha_resources", func() error { return c.collectHAResources(ctx, &batch) })
	}
	if c.cfg.Collectors.Firewall {
		_ = run("firewall", func() error { return c.collectFirewall(ctx, &batch) })
	}
	if c.cfg.Collectors.Access {
		_ = run("access_users", func() error { return c.collectUsers(ctx, &batch) })
		_ = run("access_roles", func() error { return c.collectRoles(ctx, &batch) })
	}
	if c.cfg.Collectors.ACL {
		_ = run("acl", func() error { return c.collectACL(ctx, &batch) })
	}
	if c.cfg.Collectors.Certificates {
		_ = run("certificates", func() error { return c.collectCertificates(ctx, &batch) })
	}
	if c.cfg.Collectors.ACME {
		_ = run("acme", func() error { return c.collectACME(ctx, &batch) })
	}
	if c.cfg.Collectors.MetricServers {
		_ = run("metric_servers", func() error { return c.collectMetricServers(ctx, &batch) })
	}
	if c.cfg.Collectors.ClusterOptions {
		_ = run("cluster_options", func() error { return c.collectClusterOptions(ctx, &batch) })
	}
	if c.cfg.Collectors.Subscription {
		_ = run("subscription", func() error { return c.collectSubscription(ctx, &batch) })
	}
	if c.cfg.Collectors.Replication {
		_ = run("replication", func() error { return c.collectReplication(ctx, &batch) })
	}

	clusterObs := findObservation(&batch, "cluster", "cluster")
	clusterObs.Set("api_available", contract.TypeGauge, "boolean", boolToInt(versionErr == nil))
	clusterObs.Set("collector_failures", contract.TypeGauge, "count", float64(len(failures)))
	clusterObs.Set("collector_error", contract.TypeInfo, "string", strings.Join(failures, " | "))
	clusterObs.Status = "ok"
	if len(failures) > 0 {
		clusterObs.Status = "degraded"
		clusterObs.Error = strings.Join(failures, " | ")
	}
	for i := range batch.Observations {
		batch.Observations[i].SetLabel("context", c.hostName)
	}
	if err := batch.Validate(); err != nil {
		return batch, fmt.Errorf("generated invalid batch: %w", err)
	}
	return batch, nil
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
		span.StatusMessage = safeError(err)
	}
	span.SetAttribute("collector", name)
	return span
}

func safeError(err error) string {
	if err == nil {
		return ""
	}
	return client.Redact(err.Error())
}

func (c *Collector) collectVersion(batch *contract.Batch, raw any) {
	doc := payloadMap(raw)
	cluster := findObservation(batch, "cluster", "cluster")
	setString(cluster, "pve_version", mapValue(doc, "version"))
	setString(cluster, "pve_release", mapValue(doc, "release"))
	setString(cluster, "pve_repoid", mapValue(doc, "repoid"))
	setBool(cluster, "pve_cors_enabled", "boolean", asBool(mapValue(doc, "enable_cors")))
}

func (c *Collector) collectClusterStatus(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/status", &raw); err != nil {
		return err
	}
	cluster := findObservation(batch, "cluster", "cluster")
	var onlineNodes, totalNodes float64
	var quorate float64
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		switch asString(mapValue(item, "type")) {
		case "cluster":
			setString(cluster, "cluster_name", mapValue(item, "name"))
			setString(cluster, "cluster_id", mapValue(item, "id"))
			quorate = asFloat(mapValue(item, "quorate"))
			setFloat(cluster, "cluster_version", "count", asFloat(mapValue(item, "version")))
		case "node":
			totalNodes++
			if asString(mapValue(item, "online")) == "1" || asBool(mapValue(item, "online")) {
				onlineNodes++
			}
		}
	}
	setFloat(cluster, "nodes_total", "count", totalNodes)
	setFloat(cluster, "nodes_online", "count", onlineNodes)
	setFloat(cluster, "quorate", "boolean", quorate)
	return nil
}

func (c *Collector) collectClusterResources(ctx context.Context, batch *contract.Batch) error {
	vmRows, err := c.collectResourceType(ctx, batch, "vm")
	if err != nil {
		return err
	}
	storageRows, err := c.collectResourceType(ctx, batch, "storage")
	if err != nil {
		return err
	}
	batch.AddDiscovery("vm", vmRows)
	batch.AddDiscovery("container", filterRows(vmRows, "kind", "lxc"))
	batch.AddDiscovery("storage", storageRows)
	return nil
}

func (c *Collector) collectResourceType(ctx context.Context, batch *contract.Batch, resourceType string) ([]map[string]string, error) {
	var raw any
	path := "/cluster/resources?type=" + url.QueryEscape(resourceType)
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return nil, err
	}
	nodeInclude, err := compileInclude(c.cfg.Filters.NodeInclude)
	if err != nil {
		return nil, err
	}
	nodeExclude, err := compileExclude(c.cfg.Filters.NodeExclude)
	if err != nil {
		return nil, err
	}
	guestInclude, err := compileInclude(c.cfg.Filters.GuestNameInclude)
	if err != nil {
		return nil, err
	}
	guestExclude, err := compileExclude(c.cfg.Filters.GuestNameExclude)
	if err != nil {
		return nil, err
	}

	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		node := asString(mapValue(item, "node"))
		nodeAllowed := nodeInclude.MatchString(node) && (nodeExclude == nil || !nodeExclude.MatchString(node))
		switch resourceType {
		case "vm":
			id := asString(mapValue(item, "vmid"))
			if id == "" {
				continue
			}
			kind := asString(mapValue(item, "type"))
			name := asString(mapValue(item, "name"))
			if !nodeAllowed || !guestInclude.MatchString(name) || (guestExclude != nil && guestExclude.MatchString(name)) {
				continue
			}
			entity := "vm"
			if kind == "lxc" {
				entity = "container"
			}
			obs := contract.NewObservation(entity, id, name)
			obs.Status = asString(mapValue(item, "status"))
			obs.SetLabel("node", asString(mapValue(item, "node")))
			setFloat(&obs, "vmid", "count", asFloat(mapValue(item, "vmid")))
			setFloat(&obs, "cpu_usage", "fraction", asFloat(mapValue(item, "cpu")))
			setFloat(&obs, "cpus", "count", asFloat(mapValue(item, "cpus")))
			setFloat(&obs, "maxcpu", "count", asFloat(mapValue(item, "maxcpu")))
			setFloat(&obs, "memory_usage_bytes", "bytes", asFloat(mapValue(item, "mem")))
			setFloat(&obs, "memory_max_bytes", "bytes", asFloat(mapValue(item, "maxmem")))
			setFloat(&obs, "disk_usage_bytes", "bytes", asFloat(mapValue(item, "disk")))
			setFloat(&obs, "disk_max_bytes", "bytes", asFloat(mapValue(item, "maxdisk")))
			setFloat(&obs, "uptime_seconds", "seconds", asFloat(mapValue(item, "uptime")))
			setFloat(&obs, "net_in_bytes", "bytes", asFloat(mapValue(item, "netin")))
			setFloat(&obs, "net_out_bytes", "bytes", asFloat(mapValue(item, "netout")))
			setFloat(&obs, "disk_read_bytes", "bytes", asFloat(mapValue(item, "diskread")))
			setFloat(&obs, "disk_write_bytes", "bytes", asFloat(mapValue(item, "diskwrite")))
			setBool(&obs, "template", "boolean", asBool(mapValue(item, "template")))
			batch.MergeObservation(obs)
			rows = append(rows, map[string]string{
				"id": id, "vmid": id, "name": name, "kind": kind,
				"node": asString(mapValue(item, "node")), "status": obs.Status,
			})
		case "storage":
			if !nodeAllowed {
				continue
			}
			id := asString(mapValue(item, "id"))
			storage := asString(mapValue(item, "storage"))
			if id == "" {
				id = storage
			}
			if id == "" {
				continue
			}
			obs := contract.NewObservation("storage", id, storage)
			obs.SetLabel("node", asString(mapValue(item, "node")))
			setString(&obs, "storage_type", mapValue(item, "type"))
			setFloat(&obs, "total_bytes", "bytes", asFloat(mapValue(item, "total")))
			setFloat(&obs, "used_bytes", "bytes", asFloat(mapValue(item, "used")))
			setFloat(&obs, "available_bytes", "bytes", asFloat(mapValue(item, "avail")))
			setBool(&obs, "enabled", "boolean", asBool(mapValue(item, "enabled")))
			setBool(&obs, "shared", "boolean", asBool(mapValue(item, "shared")))
			batch.MergeObservation(obs)
			rows = append(rows, map[string]string{
				"id": id, "storage": storage, "node": asString(mapValue(item, "node")),
				"type": asString(mapValue(item, "type")),
			})
		}
	}
	return rows, nil
}

func (c *Collector) collectNodes(ctx context.Context, batch *contract.Batch) ([]map[string]string, error) {
	var raw any
	if err := c.client.GetJSON(ctx, "/nodes", &raw); err != nil {
		return nil, err
	}
	include, err := compileInclude(c.cfg.Filters.NodeInclude)
	if err != nil {
		return nil, err
	}
	exclude, err := compileExclude(c.cfg.Filters.NodeExclude)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		name := asString(mapValue(item, "node"))
		if name == "" || !include.MatchString(name) || (exclude != nil && exclude.MatchString(name)) {
			continue
		}
		obs := contract.NewObservation("node", name, name)
		obs.Status = asString(mapValue(item, "status"))
		obs.SetLabel("node", name)
		setFloat(&obs, "cpus", "count", asFloat(mapValue(item, "maxcpu")))
		setFloat(&obs, "memory_total_bytes", "bytes", asFloat(mapValue(item, "maxmem")))
		setFloat(&obs, "memory_used_bytes", "bytes", asFloat(mapValue(item, "mem")))
		setFloat(&obs, "disk_total_bytes", "bytes", asFloat(mapValue(item, "maxdisk")))
		setFloat(&obs, "disk_used_bytes", "bytes", asFloat(mapValue(item, "disk")))
		setFloat(&obs, "uptime_seconds", "seconds", asFloat(mapValue(item, "uptime")))
		setBool(&obs, "level", "boolean", asBool(mapValue(item, "level")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"node": name, "status": obs.Status})
	}
	batch.AddDiscovery("node", rows)
	return rows, nil
}

func (c *Collector) collectNodeStatus(ctx context.Context, batch *contract.Batch, node string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/status"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	obs := contract.NewObservation("node", node, node)
	obs.SetLabel("node", node)
	setString(&obs, "pve_version", mapValue(doc, "pveversion"))
	setFloat(&obs, "uptime_seconds", "seconds", asFloat(mapValue(doc, "uptime")))
	setFloat(&obs, "cpu_usage", "fraction", asFloat(mapValue(doc, "cpu")))
	setFloat(&obs, "iowait", "fraction", asFloat(mapValue(doc, "iowait")))
	setFloat(&obs, "idle", "fraction", asFloat(mapValue(doc, "idle")))
	for index, name := range []string{"load_average_1m", "load_average_5m", "load_average_15m"} {
		if values := asStringSlice(mapValue(doc, "loadavg")); index < len(values) {
			setFloat(&obs, name, "load", parseFloat(values[index]))
		}
	}
	for metric, key := range map[string]string{
		"memory_total_bytes": "total", "memory_used_bytes": "used", "memory_free_bytes": "free",
	} {
		setFloatFrom(&obs, metric, "bytes", mapValue(nestedMap(doc, "memory"), key))
	}
	for metric, key := range map[string]string{
		"rootfs_total_bytes": "total", "rootfs_used_bytes": "used", "rootfs_free_bytes": "free",
	} {
		setFloatFrom(&obs, metric, "bytes", mapValue(nestedMap(doc, "rootfs"), key))
	}
	for metric, key := range map[string]string{
		"swap_total_bytes": "total", "swap_used_bytes": "used", "swap_free_bytes": "free",
	} {
		setFloatFrom(&obs, metric, "bytes", mapValue(nestedMap(doc, "swap"), key))
	}
	batch.MergeObservation(obs)
	return nil
}

func (c *Collector) collectNodeDisks(ctx context.Context, batch *contract.Batch, node string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/disks/list"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		id := asString(mapValue(item, "id"))
		if id == "" {
			continue
		}
		obs := contract.NewObservation("disk", node+"/"+id, asString(mapValue(item, "model")))
		obs.SetLabel("node", node)
		setString(&obs, "model", mapValue(item, "model"))
		setString(&obs, "vendor", mapValue(item, "vendor"))
		setString(&obs, "disk_type", mapValue(item, "type"))
		setString(&obs, "health", mapValue(item, "health"))
		setFloat(&obs, "size_bytes", "bytes", asFloat(mapValue(item, "size")))
		setFloat(&obs, "rpm", "count", asFloat(mapValue(item, "rpm")))
		setBool(&obs, "rotational", "boolean", asBool(mapValue(item, "rotational")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "node": node, "type": asString(mapValue(item, "type")),
			"model": sanitizeSegment(asString(mapValue(item, "model"))),
		})
	}
	batch.AddDiscovery("node_disk", rows)
	return nil
}

func (c *Collector) collectNodeNetwork(ctx context.Context, batch *contract.Batch, node string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/network"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		iface := asString(mapValue(item, "iface"))
		if iface == "" {
			continue
		}
		id := node + "/" + iface
		obs := contract.NewObservation("network", id, iface)
		obs.SetLabel("node", node)
		setString(&obs, "interface_type", mapValue(item, "type"))
		setString(&obs, "method", mapValue(item, "method"))
		setFloat(&obs, "mtu", "count", asFloat(mapValue(item, "mtu")))
		setBool(&obs, "active", "boolean", asBool(mapValue(item, "active")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "node": node, "interface": iface,
			"type": asString(mapValue(item, "type")),
		})
	}
	batch.AddDiscovery("network", rows)
	return nil
}

func (c *Collector) collectNodeStorage(ctx context.Context, batch *contract.Batch, node string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/storage"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		storage := asString(mapValue(item, "storage"))
		if storage == "" {
			continue
		}
		id := node + "/" + storage
		obs := contract.NewObservation("storage", id, storage)
		obs.SetLabel("node", node)
		setString(&obs, "storage_type", mapValue(item, "type"))
		setString(&obs, "content", mapValue(item, "content"))
		setFloat(&obs, "total_bytes", "bytes", asFloat(mapValue(item, "total")))
		setFloat(&obs, "used_bytes", "bytes", asFloat(mapValue(item, "used")))
		setFloat(&obs, "available_bytes", "bytes", asFloat(mapValue(item, "avail")))
		setBool(&obs, "active", "boolean", asBool(mapValue(item, "active")))
		setBool(&obs, "enabled", "boolean", asBool(mapValue(item, "enabled")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "node": node, "storage": storage,
			"type": asString(mapValue(item, "type")),
		})
	}
	batch.AddDiscovery("storage", rows)
	return nil
}

func (c *Collector) collectGuestList(ctx context.Context, batch *contract.Batch, node, kind string) ([]map[string]string, error) {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/" + kind
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return nil, err
	}
	include, err := compileInclude(c.cfg.Filters.GuestNameInclude)
	if err != nil {
		return nil, err
	}
	exclude, err := compileExclude(c.cfg.Filters.GuestNameExclude)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		id := asString(mapValue(item, "vmid"))
		name := asString(mapValue(item, "name"))
		if id == "" || !include.MatchString(name) || (exclude != nil && exclude.MatchString(name)) {
			continue
		}
		entity := "vm"
		if kind == "lxc" {
			entity = "container"
		}
		obs := contract.NewObservation(entity, id, name)
		obs.Status = asString(mapValue(item, "status"))
		obs.SetLabel("node", node)
		setFloat(&obs, "vmid", "count", asFloat(mapValue(item, "vmid")))
		setFloat(&obs, "cpus", "count", asFloat(mapValue(item, "cpus")))
		setFloat(&obs, "memory_usage_bytes", "bytes", asFloat(mapValue(item, "mem")))
		setFloat(&obs, "memory_max_bytes", "bytes", asFloat(mapValue(item, "maxmem")))
		setFloat(&obs, "disk_usage_bytes", "bytes", asFloat(mapValue(item, "disk")))
		setFloat(&obs, "disk_max_bytes", "bytes", asFloat(mapValue(item, "maxdisk")))
		setFloat(&obs, "uptime_seconds", "seconds", asFloat(mapValue(item, "uptime")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "vmid": id, "name": name, "kind": kind,
			"node": node, "status": obs.Status,
		})
	}
	return rows, nil
}

func (c *Collector) collectTasks(ctx context.Context, batch *contract.Batch, node string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/tasks"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	items := payloadArray(raw)
	if limit := c.cfg.Collectors.MaxTasks; limit > 0 && len(items) > limit {
		items = items[:limit]
	}
	failed := float64(0)
	for _, rawItem := range items {
		item := asMap(rawItem)
		upid := asString(mapValue(item, "upid"))
		if upid == "" {
			continue
		}
		status := asString(mapValue(item, "status"))
		obs := contract.NewObservation("task", upid, sanitizeSegment(asString(mapValue(item, "type"))))
		obs.Status = status
		obs.SetLabel("node", node)
		setString(&obs, "task_type", mapValue(item, "type"))
		setFloat(&obs, "start_timestamp", "seconds", asFloat(mapValue(item, "starttime")))
		setFloat(&obs, "end_timestamp", "seconds", asFloat(mapValue(item, "endtime")))
		setBool(&obs, "success", "boolean", strings.EqualFold(status, "OK"))
		batch.MergeObservation(obs)
		if !strings.EqualFold(status, "OK") {
			failed++
			record := contract.NewLogRecord("task", upid, "WARN", 9, "task finished with status "+status)
			record.SetAttribute("node", node)
			batch.AddLog(record)
		}
		rows = append(rows, map[string]string{
			"upid": upid, "node": node, "type": sanitizeSegment(asString(mapValue(item, "type"))),
			"status": sanitizeSegment(status),
		})
	}
	batch.AddDiscovery("task", rows)
	nodeObs := findObservation(batch, "node", node)
	setFloat(nodeObs, "tasks_total", "count", float64(len(items)))
	setFloat(nodeObs, "tasks_failed", "count", failed)
	return nil
}

// compileInclude and compileExclude keep discovery bounded by operator rules.
func compileInclude(pattern string) (*regexp.Regexp, error) {
	if strings.TrimSpace(pattern) == "" {
		return regexp.MustCompile(`.*`), nil
	}
	return regexp.Compile(pattern)
}

func compileExclude(pattern string) (*regexp.Regexp, error) {
	if strings.TrimSpace(pattern) == "" {
		return nil, nil
	}
	return regexp.Compile(pattern)
}

// appendDiscovery adds rows to an existing discovery. AddDiscovery replaces a
// discovery, which would drop rows collected for earlier guests or nodes.
func appendDiscovery(batch *contract.Batch, name string, rows []map[string]string) {
	for i := range batch.Discoveries {
		if batch.Discoveries[i].Name == name {
			batch.Discoveries[i].Data = append(batch.Discoveries[i].Data, rows...)
			return
		}
	}
	batch.AddDiscovery(name, rows)
}

// helpers shared by all collector files.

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

func limitedRows(rows []map[string]string, limit int) []map[string]string {
	if limit < 1 || limit > len(rows) {
		return rows
	}
	return rows[:limit]
}

func filterRows(rows []map[string]string, key, want string) []map[string]string {
	out := []map[string]string{}
	for _, row := range rows {
		if row[key] == want {
			out = append(out, row)
		}
	}
	return out
}

func payload(raw any) any {
	doc := asMap(raw)
	if value, ok := doc["data"]; ok {
		return value
	}
	return raw
}

func payloadMap(raw any) map[string]any { return asMap(payload(raw)) }

func payloadArray(raw any) []any { return asArray(payload(raw)) }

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

func asMap(value any) map[string]any {
	if m, ok := value.(map[string]any); ok {
		return m
	}
	return map[string]any{}
}

func asArray(value any) []any {
	if a, ok := value.([]any); ok {
		return a
	}
	return nil
}

func asString(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case bool:
		return strconv.FormatBool(v)
	default:
		return ""
	}
}

func asFloat(value any) float64 {
	switch v := value.(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case bool:
		return boolToInt(v)
	case string:
		if parsed, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
			return parsed
		}
	}
	return 0
}

func asBool(value any) bool {
	switch v := value.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case int:
		return v != 0
	case string:
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "1", "true", "yes", "on":
			return true
		default:
			return false
		}
	}
	return false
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

func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}

func boolToInt(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func setString(obs *contract.Observation, name string, value any) {
	if text := client.Redact(asString(value)); text != "" {
		obs.Set(name, contract.TypeInfo, "string", text)
	}
}

func setFloat(obs *contract.Observation, name, unit string, value float64) {
	obs.Set(name, contract.TypeGauge, unit, value)
}

func setBool(obs *contract.Observation, name, unit string, value bool) {
	obs.Set(name, contract.TypeGauge, unit, boolToInt(value))
}

func setFloatFrom(obs *contract.Observation, name, unit string, value any) {
	if value == nil {
		return
	}
	obs.Set(name, contract.TypeGauge, unit, asFloat(value))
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
