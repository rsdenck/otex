package collector

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-ve/internal/contract"
)

type runFunc func(name string, fn func() error) error

var (
	diskKeyPattern    = regexp.MustCompile(`^(virtio|scsi|ide|sata|nvme)[0-9]+$`)
	mpKeyPattern      = regexp.MustCompile(`^mp[0-9]+$`)
	netKeyPattern     = regexp.MustCompile(`^net[0-9]+$`)
	sensitiveKeyCheck = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key|ssh|ciuser|key)`)
)

// collectGuestDetails fetches status, configuration and snapshots of one guest.
// Each request is an independent collector with its own span and failure.
func (c *Collector) collectGuestDetails(ctx context.Context, batch *contract.Batch, run runFunc, guest map[string]string) {
	id, kind, node := guest["id"], guest["kind"], guest["node"]
	if id == "" {
		return
	}
	entity := "vm"
	if kind == "lxc" {
		entity = "container"
	}
	suffix := "/" + node + "/" + id + "/" + kind
	statusEnabled, configEnabled, snapshotsEnabled := c.cfg.Collectors.QEMUStatus, c.cfg.Collectors.QEMUConfig, c.cfg.Collectors.QEMUSnapshots
	if kind == "lxc" {
		statusEnabled, configEnabled, snapshotsEnabled = c.cfg.Collectors.LXCStatus, c.cfg.Collectors.LXCConfig, c.cfg.Collectors.LXCSnapshots
	}
	if statusEnabled {
		_ = run("guest_status"+suffix, func() error { return c.collectGuestStatus(ctx, batch, entity, id, node, kind) })
	}
	if configEnabled {
		_ = run("guest_config"+suffix, func() error { return c.collectGuestConfig(ctx, batch, entity, id, node, kind) })
	}
	if snapshotsEnabled {
		_ = run("guest_snapshots"+suffix, func() error { return c.collectGuestSnapshots(ctx, batch, entity, id, node, kind) })
	}
}

func (c *Collector) collectGuestStatus(ctx context.Context, batch *contract.Batch, entity, id, node, kind string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/" + kind + "/" + url.PathEscape(id) + "/status/current"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	obs := contract.NewObservation(entity, id, asString(mapValue(doc, "name")))
	obs.Status = asString(mapValue(doc, "status"))
	obs.SetLabel("node", node)
	setFloat(&obs, "vmid", "count", asFloat(mapValue(doc, "vmid")))
	setFloat(&obs, "pid", "count", asFloat(mapValue(doc, "pid")))
	setFloat(&obs, "cpus", "count", asFloat(mapValue(doc, "cpus")))
	setFloat(&obs, "cpu_usage", "fraction", asFloat(mapValue(doc, "cpu")))
	setFloat(&obs, "memory_usage_bytes", "bytes", asFloat(mapValue(doc, "mem")))
	setFloat(&obs, "memory_max_bytes", "bytes", asFloat(mapValue(doc, "maxmem")))
	setFloat(&obs, "disk_usage_bytes", "bytes", asFloat(mapValue(doc, "disk")))
	setFloat(&obs, "disk_max_bytes", "bytes", asFloat(mapValue(doc, "maxdisk")))
	setFloat(&obs, "net_in_bytes", "bytes", asFloat(mapValue(doc, "netin")))
	setFloat(&obs, "net_out_bytes", "bytes", asFloat(mapValue(doc, "netout")))
	setFloat(&obs, "disk_read_bytes", "bytes", asFloat(mapValue(doc, "diskread")))
	setFloat(&obs, "disk_write_bytes", "bytes", asFloat(mapValue(doc, "diskwrite")))
	setFloat(&obs, "uptime_seconds", "seconds", asFloat(mapValue(doc, "uptime")))
	setBool(&obs, "agent_enabled", "boolean", asBool(mapValue(doc, "agent")))
	batch.MergeObservation(obs)
	return nil
}

func (c *Collector) collectGuestConfig(ctx context.Context, batch *contract.Batch, entity, id, node, kind string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/" + kind + "/" + url.PathEscape(id) + "/config"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	obs := contract.NewObservation(entity, id, "")
	obs.SetLabel("node", node)
	vmDiskRows := []map[string]string{}
	containerDiskRows := []map[string]string{}
	interfaceRows := []map[string]string{}
	for _, key := range sortedKeys(doc) {
		if sensitiveKeyCheck.MatchString(key) {
			continue
		}
		value := asString(mapValue(doc, key))
		switch {
		case diskKeyPattern.MatchString(key) || mpKeyPattern.MatchString(key) || key == "rootfs":
			fields := parseKV(value)
			diskEntity := "vm_disk"
			if kind == "lxc" {
				diskEntity = "container_disk"
			}
			diskObs := contract.NewObservation(diskEntity, id+"/"+key, key)
			diskObs.SetLabel("guest_id", id)
			diskObs.SetLabel("node", node)
			setString(&diskObs, "storage", firstToken(value))
			setFloatFrom(&diskObs, "size_bytes", "bytes", parseSize(mapValue(fields, "size")))
			setBool(&diskObs, "backup_enabled", "boolean", !strings.EqualFold(asString(mapValue(fields, "backup")), "0"))
			setBool(&diskObs, "readonly", "boolean", asBool(mapValue(fields, "ro")))
			batch.MergeObservation(diskObs)
			diskDiscovery := map[string]string{
				"id": id + "/" + key, "guest_id": id, "disk": key, "node": node,
			}
			if diskEntity == "container_disk" {
				containerDiskRows = append(containerDiskRows, diskDiscovery)
			} else {
				vmDiskRows = append(vmDiskRows, diskDiscovery)
			}
		case netKeyPattern.MatchString(key):
			fields := parseKV(value)
			interfaceEntity := "vm_interface"
			if kind == "lxc" {
				interfaceEntity = "vm_interface"
			}
			netObs := contract.NewObservation(interfaceEntity, id+"/"+key, key)
			netObs.SetLabel("guest_id", id)
			netObs.SetLabel("node", node)
			setString(&netObs, "model", firstModel(value))
			setString(&netObs, "bridge", mapValue(fields, "bridge"))
			setFloatFrom(&netObs, "mtu", "count", mapValue(fields, "mtu"))
			setBool(&netObs, "firewall", "boolean", asBool(mapValue(fields, "firewall")))
			batch.MergeObservation(netObs)
			interfaceRows = append(interfaceRows, map[string]string{
				"id": id + "/" + key, "guest_id": id, "interface": key, "node": node,
			})
		}
	}
	setFloatFrom(&obs, "cores", "count", mapValue(doc, "cores"))
	setFloatFrom(&obs, "sockets", "count", mapValue(doc, "sockets"))
	setFloatFrom(&obs, "memory_configured_bytes", "bytes", multiplyFloat(mapValue(doc, "memory"), 1<<20))
	setFloat(&obs, "disks_total", "count", float64(len(vmDiskRows)+len(containerDiskRows)))
	setFloat(&obs, "interfaces_total", "count", float64(len(interfaceRows)))
	batch.MergeObservation(obs)
	appendDiscovery(batch, "vm_disk", vmDiskRows)
	appendDiscovery(batch, "container_disk", containerDiskRows)
	appendDiscovery(batch, "vm_interface", interfaceRows)
	return nil
}

func (c *Collector) collectGuestSnapshots(ctx context.Context, batch *contract.Batch, entity, id, node, kind string) error {
	var raw any
	path := "/nodes/" + url.PathEscape(node) + "/" + kind + "/" + url.PathEscape(id) + "/snapshot"
	if err := c.client.GetJSON(ctx, path, &raw); err != nil {
		return err
	}
	items := payloadArray(raw)
	rows := []map[string]string{}
	var withState float64
	for _, rawItem := range items {
		item := asMap(rawItem)
		name := asString(mapValue(item, "name"))
		if name == "" {
			continue
		}
		if asBool(mapValue(item, "vmstate")) {
			withState++
		}
		rows = append(rows, map[string]string{
			"id": id + "/" + sanitizeSegment(name), "guest_id": id, "name": sanitizeSegment(name),
			"kind": kind, "node": node,
		})
		record := contract.NewLogRecord("snapshot", id+"/"+sanitizeSegment(name), "INFO", 9, "snapshot recorded")
		record.SetAttribute("guest_id", id)
		record.SetAttribute("node", node)
		batch.AddLog(record)
	}
	obs := contract.NewObservation(entity, id, "")
	obs.SetLabel("node", node)
	setFloat(&obs, "snapshots_total", "count", float64(len(rows)))
	setFloat(&obs, "snapshots_with_state", "count", withState)
	batch.MergeObservation(obs)
	appendDiscovery(batch, "guest_snapshot", rows)
	return nil
}

func (c *Collector) collectStorageContent(ctx context.Context, batch *contract.Batch, nodes []map[string]string) error {
	rows := []map[string]string{}
	for _, nodeRow := range limitedRows(nodes, c.cfg.Collectors.MaxNodes) {
		node := nodeRow["node"]
		if node == "" {
			continue
		}
		var raw any
		storagesPath := "/nodes/" + url.PathEscape(node) + "/storage"
		if err := c.client.GetJSON(ctx, storagesPath, &raw); err != nil {
			c.logger.Warn("storage list failed for backup scan", "node", node, "error", safeError(err))
			continue
		}
		storages := map[string]bool{}
		for _, rawStorage := range payloadArray(raw) {
			storage := asMap(rawStorage)
			name := asString(mapValue(storage, "storage"))
			if name == "" {
				continue
			}
			if strings.Contains(asString(mapValue(storage, "content")), "backup") {
				storages[name] = true
			}
		}
		names := make([]string, 0, len(storages))
		for name := range storages {
			names = append(names, name)
		}
		sort.Strings(names)
		for index, storageName := range names {
			if index >= 20 {
				break
			}
			path := "/nodes/" + url.PathEscape(node) + "/storage/" + url.PathEscape(storageName) + "/content"
			var contentRaw any
			if err := c.client.GetJSON(ctx, path, &contentRaw); err != nil {
				c.logger.Warn("storage content failed", "node", node, "storage", storageName, "error", safeError(err))
				continue
			}
			for _, rawItem := range payloadArray(contentRaw) {
				item := asMap(rawItem)
				volID := asString(mapValue(item, "volid"))
				if volID == "" || !strings.Contains(volID, "vzdump") {
					continue
				}
				created := asFloat(mapValue(item, "ctime"))
				if c.cfg.Collectors.BackupLookback > 0 && created > 0 && time.Now().Unix()-int64(created) > int64(c.cfg.Collectors.BackupLookback) {
					continue
				}
				obs := contract.NewObservation("backup", volID, sanitizeSegment(lastSegment(volID)))
				obs.SetLabel("node", node)
				obs.SetLabel("storage", storageName)
				setString(&obs, "format", mapValue(item, "format"))
				setFloat(&obs, "size_bytes", "bytes", asFloat(mapValue(item, "size")))
				setFloat(&obs, "created_timestamp", "seconds", created)
				batch.MergeObservation(obs)
				rows = append(rows, map[string]string{
					"id": volID, "node": node, "storage": storageName,
					"format": sanitizeSegment(asString(mapValue(item, "format"))),
				})
			}
		}
	}
	appendDiscovery(batch, "backup", rows)
	return nil
}

func (c *Collector) collectBackups(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/backup", &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		id := asString(mapValue(item, "id"))
		if id == "" {
			continue
		}
		obs := contract.NewObservation("backup", id, sanitizeSegment(asString(mapValue(item, "type"))))
		obs.SetLabel("vmid", asString(mapValue(item, "vmid")))
		setString(&obs, "mode", mapValue(item, "mode"))
		setString(&obs, "schedule", mapValue(item, "schedule"))
		setBool(&obs, "enabled", "boolean", asBool(mapValue(item, "enabled")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "vmid": asString(mapValue(item, "vmid")),
			"storage": asString(mapValue(item, "storage")),
			"type":    sanitizeSegment(asString(mapValue(item, "type"))),
		})
	}
	batch.AddDiscovery("backup_job", rows)
	return nil
}

func (c *Collector) collectHAStatus(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/ha/status/current", &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		sid := asString(mapValue(item, "sid"))
		if sid == "" {
			continue
		}
		obs := contract.NewObservation("ha_resource", sid, sanitizeSegment(asString(mapValue(item, "type"))))
		obs.Status = asString(mapValue(item, "status"))
		obs.SetLabel("node", asString(mapValue(item, "node")))
		setString(&obs, "ha_state", mapValue(item, "state"))
		setString(&obs, "ha_type", mapValue(item, "type"))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": sid, "sid": sid, "type": sanitizeSegment(asString(mapValue(item, "type"))),
			"node": asString(mapValue(item, "node")), "status": sanitizeSegment(asString(mapValue(item, "status"))),
		})
	}
	batch.AddDiscovery("ha_resource", rows)
	return nil
}

func (c *Collector) collectHAResources(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/ha/resources", &raw); err != nil {
		return err
	}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		sid := asString(mapValue(item, "sid"))
		if sid == "" {
			continue
		}
		obs := contract.NewObservation("ha_resource", sid, "")
		obs.SetLabel("node", asString(mapValue(item, "node")))
		setBool(&obs, "ha_configured", "boolean", true)
		setFloatFrom(&obs, "max_relocate", "count", mapValue(item, "max_relocate"))
		setFloatFrom(&obs, "max_restart", "count", mapValue(item, "max_restart"))
		batch.MergeObservation(obs)
	}
	return nil
}

func (c *Collector) collectFirewall(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/firewall/rules", &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		position := asString(mapValue(item, "pos"))
		if position == "" {
			continue
		}
		id := "rule/" + position
		obs := contract.NewObservation("firewall_rule", id, sanitizeSegment(asString(mapValue(item, "type"))))
		setString(&obs, "rule_action", mapValue(item, "action"))
		setString(&obs, "rule_type", mapValue(item, "type"))
		setFloatFrom(&obs, "position", "count", mapValue(item, "pos"))
		setBool(&obs, "enabled", "boolean", asBool(mapValue(item, "enable")))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": id, "pos": position, "type": sanitizeSegment(asString(mapValue(item, "type"))),
			"action": sanitizeSegment(asString(mapValue(item, "action"))),
		})
	}
	batch.AddDiscovery("firewall_rule", rows)
	return nil
}

func (c *Collector) collectUsers(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/access/users", &raw); err != nil {
		return err
	}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		userID := asString(mapValue(item, "userid"))
		if userID == "" {
			continue
		}
		obs := contract.NewObservation("user_metadata", userID, "")
		setBool(&obs, "enabled", "boolean", asBool(mapValue(item, "enable")))
		setFloatFrom(&obs, "expiry_timestamp", "seconds", mapValue(item, "expiry"))
		setFloat(&obs, "key_count", "count", float64(len(asArray(mapValue(item, "keys")))))
		batch.MergeObservation(obs)
	}
	return nil
}

func (c *Collector) collectRoles(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/access/roles", &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	rows := []map[string]string{}
	for _, roleID := range sortedKeys(doc) {
		role := asMap(mapValue(doc, roleID))
		obs := contract.NewObservation("role", roleID, "")
		setFloat(&obs, "privileges_total", "count", float64(len(asMap(mapValue(role, "privileges")))))
		setFloatFrom(&obs, "propagate", "boolean", mapValue(role, "propagate"))
		setFloatFrom(&obs, "special", "boolean", mapValue(role, "special"))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"id": roleID, "name": sanitizeSegment(roleID)})
	}
	batch.AddDiscovery("role", rows)
	return nil
}

func (c *Collector) collectACL(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/access/acl", &raw); err != nil {
		return err
	}
	items := payloadArray(raw)
	paths := map[string]bool{}
	for _, rawItem := range items {
		item := asMap(rawItem)
		if path := asString(mapValue(item, "path")); path != "" {
			paths[path] = true
		}
	}
	cluster := findObservation(batch, "cluster", "cluster")
	setFloat(cluster, "acl_entries_total", "count", float64(len(items)))
	setFloat(cluster, "acl_paths_total", "count", float64(len(paths)))
	return nil
}

func (c *Collector) collectCertificates(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/certificates", &raw); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, rawItem := range payloadArray(raw) {
		item := asMap(rawItem)
		filename := asString(mapValue(item, "filename"))
		if filename == "" {
			continue
		}
		obs := contract.NewObservation("certificate", filename, "")
		setString(&obs, "certificate_type", mapValue(item, "type"))
		setFloatFrom(&obs, "not_before_timestamp", "seconds", mapValue(item, "notbefore"))
		setFloatFrom(&obs, "not_after_timestamp", "seconds", mapValue(item, "notafter"))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{
			"id": filename, "filename": sanitizeSegment(filename),
			"type": sanitizeSegment(asString(mapValue(item, "type"))),
		})
	}
	batch.AddDiscovery("certificate", rows)
	return nil
}

func (c *Collector) collectACME(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/acme/plugins", &raw); err != nil {
		return err
	}
	items := payloadArray(raw)
	var disabled float64
	if len(items) == 0 && len(payloadMap(raw)) > 0 {
		items = make([]any, 0, len(payloadMap(raw)))
		for _, value := range payloadMap(raw) {
			items = append(items, value)
		}
	}
	for _, rawItem := range items {
		if asBool(mapValue(asMap(rawItem), "disable")) {
			disabled++
		}
	}
	cluster := findObservation(batch, "cluster", "cluster")
	setFloat(cluster, "acme_plugins_total", "count", float64(len(items)))
	setFloat(cluster, "acme_plugins_disabled", "count", disabled)
	return nil
}

func (c *Collector) collectMetricServers(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/metrics/server", &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	rows := []map[string]string{}
	for _, name := range sortedKeys(doc) {
		server := asMap(mapValue(doc, name))
		id := sanitizeSegment(name)
		obs := contract.NewObservation("metric_server", id, id)
		setBool(&obs, "enabled", "boolean", !asBool(mapValue(server, "disable")))
		setFloatFrom(&obs, "port", "count", mapValue(server, "port"))
		setFloatFrom(&obs, "timeout", "seconds", mapValue(server, "timeout"))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"id": id, "type": id})
	}
	batch.AddDiscovery("metric_server", rows)
	return nil
}

func (c *Collector) collectClusterOptions(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/options", &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	cluster := findObservation(batch, "cluster", "cluster")
	setFloat(cluster, "cluster_options_total", "count", float64(len(doc)))
	setFloatFrom(cluster, "cluster_next_id", "count", mapValue(doc, "nextid"))
	setFloatFrom(cluster, "cluster_max_workers", "count", mapValue(doc, "maxworkers"))
	return nil
}

func (c *Collector) collectSubscription(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/subscription", &raw); err != nil {
		return err
	}
	doc := payloadMap(raw)
	cluster := findObservation(batch, "cluster", "cluster")
	status := asString(mapValue(doc, "status"))
	setString(cluster, "subscription_status", status)
	setString(cluster, "subscription_level", mapValue(doc, "level"))
	setBool(cluster, "subscription_active", "boolean", strings.EqualFold(status, "Active"))
	setFloatFrom(cluster, "subscription_next_due", "seconds", mapValue(doc, "next_due"))
	setFloatFrom(cluster, "subscription_last_check", "seconds", mapValue(doc, "last_check"))
	return nil
}

func (c *Collector) collectReplication(ctx context.Context, batch *contract.Batch) error {
	var raw any
	if err := c.client.GetJSON(ctx, "/cluster/replication", &raw); err != nil {
		return err
	}
	items := payloadArray(raw)
	rows := []map[string]string{}
	var disabled float64
	for _, rawItem := range items {
		item := asMap(rawItem)
		id := asString(mapValue(item, "id"))
		if id == "" {
			continue
		}
		if asBool(mapValue(item, "disable")) {
			disabled++
		}
		rows = append(rows, map[string]string{
			"id": sanitizeSegment(id), "guest": asString(mapValue(item, "guest")),
			"target": sanitizeSegment(asString(mapValue(item, "target"))),
			"type":   sanitizeSegment(asString(mapValue(item, "type"))),
		})
	}
	cluster := findObservation(batch, "cluster", "cluster")
	setFloat(cluster, "replication_jobs_total", "count", float64(len(items)))
	setFloat(cluster, "replication_jobs_disabled", "count", disabled)
	batch.AddDiscovery("replication", rows)
	return nil
}

func sortedKeys(values map[string]any) []string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func parseKV(value string) map[string]any {
	out := map[string]any{}
	for _, part := range strings.Split(value, ",") {
		key, item, ok := strings.Cut(part, "=")
		if !ok {
			continue
		}
		out[strings.TrimSpace(key)] = strings.TrimSpace(item)
	}
	return out
}

func firstToken(value string) string {
	first, _, _ := strings.Cut(value, ",")
	first, _, _ = strings.Cut(first, ":")
	return strings.TrimSpace(first)
}

func firstModel(value string) string {
	for _, part := range strings.Split(value, ",") {
		key, item, ok := strings.Cut(part, "=")
		if ok && strings.EqualFold(strings.TrimSpace(key), "model") {
			return strings.TrimSpace(item)
		}
	}
	return ""
}

func parseSize(value any) any {
	text := asString(value)
	if text == "" {
		return nil
	}
	multiplier := float64(1)
	suffix := strings.ToUpper(text[len(text)-1:])
	switch suffix {
	case "K":
		multiplier = 1 << 10
	case "M":
		multiplier = 1 << 20
	case "G":
		multiplier = 1 << 30
	case "T":
		multiplier = 1 << 40
	default:
		if _, err := fmt.Sscanf(text, "%f", &multiplier); err != nil {
			return nil
		}
		return multiplier
	}
	number := strings.TrimSpace(text[:len(text)-1])
	parsed, err := strconv.ParseFloat(number, 64)
	if err != nil {
		return nil
	}
	return parsed * multiplier
}

func multiplyFloat(value any, factor float64) any {
	if value == nil {
		return nil
	}
	return asFloat(value) * factor
}

func lastSegment(value string) string {
	parts := strings.Split(value, "/")
	return parts[len(parts)-1]
}

// redactForExport is kept as a single entry point for any future free-text
// fields so no credential can reach the contract.
func redactForExport(value string) string { return client.Redact(value) }
