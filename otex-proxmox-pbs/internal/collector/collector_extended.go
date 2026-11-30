package collector

import (
	"context"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
)

// discoveryCollector accumulates discovery rows so repeated calls from
// different datastores or nodes do not replace each other.
type discoveryCollector struct {
	batch *contract.Batch
	rows  map[string][]map[string]string
	seen  map[string]bool
}

func newDiscoveryCollector(batch *contract.Batch) *discoveryCollector {
	return &discoveryCollector{batch: batch, rows: map[string][]map[string]string{}, seen: map[string]bool{}}
}

func (d *discoveryCollector) add(name string, row map[string]string) {
	key := name + "\x00" + row["id"] + "\x00" + row["node"] + "\x00" + row["namespace"]
	if d.seen[key] {
		return
	}
	d.seen[key] = true
	clean := make(map[string]string, len(row))
	for field, value := range row {
		clean[field] = SafeText(value)
	}
	d.rows[name] = append(d.rows[name], clean)
}

func (d *discoveryCollector) flush() {
	names := make([]string, 0, len(d.rows))
	for name := range d.rows {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		d.batch.AddDiscovery(name, d.rows[name])
	}
}

func (c *Collector) collectExtended(ctx context.Context, batch *contract.Batch, run runFunc, datastores, nodes []string) {
	discoveries := newDiscoveryCollector(batch)
	for _, store := range datastores {
		c.collectDatastoreDetails(ctx, batch, run, discoveries, store)
	}
	if c.cfg.Collectors.SyncJobs || c.cfg.Collectors.VerifyJobs {
		c.collectJobs(ctx, batch, run, discoveries)
	}
	if c.cfg.Collectors.Remotes {
		c.collectRemotes(ctx, batch, run, discoveries)
	}
	for _, node := range nodes {
		c.collectNodeDetails(ctx, batch, run, discoveries, node)
	}
	if c.cfg.Collectors.Tape {
		c.collectTape(ctx, batch, run, discoveries)
	}
	discoveries.flush()
}

func (c *Collector) collectDatastoreDetails(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector, store string) {
	if c.cfg.Collectors.Namespaces || c.cfg.Collectors.Groups || c.cfg.Collectors.Snapshots {
		_ = run("namespaces_"+store, func() error {
			var list []any
			path := "/admin/datastore/" + pathSegment(store) + "/namespace?max-depth=7"
			if err := c.client.GetJSON(ctx, path, &list); err != nil {
				return err
			}
			namespaces := []string{""}
			addNamespace := func(namespace string) {
				obs := contract.NewObservation("datastore_namespace", store+"/"+namespaceOrRoot(namespace), namespaceOrRoot(namespace))
				obs.SetLabel("datastore", store)
				merge(batch, obs)
				d.add("namespace", map[string]string{
					"id": store + "/" + namespaceOrRoot(namespace), "store": store,
					"namespace": namespaceOrRoot(namespace),
				})
			}
			addNamespace("")
			seen := map[string]bool{"": true}
			for _, item := range rows(list) {
				if len(namespaces) >= c.cfg.Collectors.MaxNamespaces {
					break
				}
				namespace := rawString(item, "ns")
				if seen[namespace] {
					continue
				}
				seen[namespace] = true
				addNamespace(namespace)
				namespaces = append(namespaces, namespace)
			}
			for _, namespace := range namespaces {
				c.collectDatastoreContent(ctx, batch, run, d, store, namespace)
			}
			return nil
		})
	}
	if c.cfg.Collectors.Chunks {
		_ = run("chunks_"+store, func() error {
			var doc map[string]any
			path := "/admin/datastore/" + pathSegment(store) + "/gc"
			if err := c.client.GetJSON(ctx, path, &doc); err != nil {
				return err
			}
			obs := contract.NewObservation("chunk", store+"/gc", store)
			obs.SetLabel("datastore", store)
			setFloat(&obs, "disk_chunks", "count", doc["disk-chunks"])
			setFloat(&obs, "disk_bytes", "bytes", doc["disk-bytes"])
			setFloat(&obs, "pending_chunks", "count", doc["pending-chunks"])
			setFloat(&obs, "pending_bytes", "bytes", doc["pending-bytes"])
			setFloat(&obs, "removed_chunks", "count", doc["removed-chunks"])
			setFloat(&obs, "removed_bytes", "bytes", doc["removed-bytes"])
			setFloat(&obs, "removed_bad", "count", doc["removed-bad"])
			setFloat(&obs, "still_bad", "count", doc["still-bad"])
			setFloat(&obs, "index_file_count", "count", doc["index-file-count"])
			setFloat(&obs, "index_data_bytes", "bytes", doc["index-data-bytes"])
			setString(&obs, "last_run_state", doc["last-run-state"])
			setFloat(&obs, "last_run_endtime", "seconds", doc["last-run-endtime"])
			setFloat(&obs, "next_run", "seconds", doc["next-run"])
			merge(batch, obs)
			return nil
		})
		_ = run("active_operations_"+store, func() error {
			var doc map[string]any
			path := "/admin/datastore/" + pathSegment(store) + "/active-operations"
			if err := c.client.GetJSON(ctx, path, &doc); err != nil {
				return err
			}
			obs := findObservation(batch, "datastore", store)
			if obs != nil {
				setFloat(obs, "active_operations", "count", len(doc))
			}
			return nil
		})
	}
}

func (c *Collector) collectDatastoreContent(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector, store, namespace string) {
	ns := namespaceOrRoot(namespace)
	suffix := "/" + ns
	query := ""
	if namespace != "" {
		query = "?ns=" + url.QueryEscape(namespace)
	}
	if c.cfg.Collectors.Groups {
		_ = run("groups_"+store+suffix, func() error {
			var list []any
			path := "/admin/datastore/" + pathSegment(store) + "/groups" + query
			if err := c.client.GetJSON(ctx, path, &list); err != nil {
				return err
			}
			limit := c.cfg.Collectors.MaxGroupsPerDatastore
			for _, item := range rows(list) {
				if limit <= 0 {
					break
				}
				limit--
				kind := rawString(item, "backup-type")
				id := rawString(item, "backup-id")
				fullID := store + "/" + ns + "/" + kind + "/" + id
				obs := contract.NewObservation("backup_group", fullID, id)
				obs.SetLabel("datastore", store)
				obs.SetLabel("namespace", ns)
				obs.SetLabel("backup_type", SafeText(kind))
				setFloat(&obs, "backup_count", "count", item["backup-count"])
				setFloat(&obs, "last_backup", "seconds", item["last-backup"])
				setFloat(&obs, "files_total", "count", len(asSlice(item["files"])))
				merge(batch, obs)
			}
			return nil
		})
	}
	if !c.cfg.Collectors.Snapshots {
		return
	}
	_ = run("snapshots_"+store+suffix, func() error {
		var list []any
		path := "/admin/datastore/" + pathSegment(store) + "/snapshots" + query
		if err := c.client.GetJSON(ctx, path, &list); err != nil {
			return err
		}
		limit := c.cfg.Collectors.MaxSnapshotsPerDatastore
		for _, item := range rows(list) {
			if limit <= 0 {
				break
			}
			limit--
			kind := rawString(item, "backup-type")
			id := rawString(item, "backup-id")
			backupTime := rawString(item, "backup-time")
			fullID := store + "/" + ns + "/" + kind + "/" + id + "/" + backupTime
			obs := contract.NewObservation("snapshot", fullID, id)
			obs.SetLabel("datastore", store)
			obs.SetLabel("namespace", ns)
			obs.SetLabel("backup_type", SafeText(kind))
			setFloat(&obs, "backup_time", "seconds", item["backup-time"])
			setFloat(&obs, "size_bytes", "bytes", item["size"])
			setFloat(&obs, "protected", "boolean", item["protected"])
			verification := asMap(item["verification"])
			setString(&obs, "verification_state", verification["state"])
			setFloat(&obs, "verification_upid_available", "boolean", boolToInt(rawString(verification, "upid") != ""))
			merge(batch, obs)
			d.add("snapshot", map[string]string{
				"id": fullID, "store": store, "namespace": ns,
				"backup_type": kind, "backup_id": id, "backup_time": backupTime,
			})
		}
		return nil
	})
}

func (c *Collector) collectJobs(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector) {
	configRows := map[string]map[string]any{}
	if c.cfg.Collectors.SyncJobs && c.cfg.Collectors.Config {
		_ = run("config_sync_jobs", func() error {
			var configured []any
			if err := c.client.GetJSON(ctx, "/config/sync", &configured); err != nil {
				return err
			}
			for _, item := range rows(configured) {
				if id := rawString(item, "id"); id != "" {
					configRows["sync/"+id] = item
				}
			}
			return nil
		})
	}
	if c.cfg.Collectors.VerifyJobs && c.cfg.Collectors.Config {
		_ = run("config_verify_jobs", func() error {
			var configured []any
			if err := c.client.GetJSON(ctx, "/config/verify", &configured); err != nil {
				return err
			}
			for _, item := range rows(configured) {
				if id := rawString(item, "id"); id != "" {
					configRows["verify/"+id] = item
				}
			}
			return nil
		})
	}
	if c.cfg.Collectors.SyncJobs {
		_ = run("sync_jobs", func() error {
			var runtime []any
			if err := c.client.GetJSON(ctx, "/admin/sync", &runtime); err != nil {
				return err
			}
			for _, item := range rows(runtime) {
				id := rawString(item, "id")
				if id == "" {
					continue
				}
				obs := contract.NewObservation("sync_job", id, id)
				obs.Status = rawString(item, "last-run-state")
				setString(&obs, "store", item["store"])
				setString(&obs, "remote", item["remote"])
				setString(&obs, "last_run_state", item["last-run-state"])
				setFloat(&obs, "last_run_endtime", "seconds", item["last-run-endtime"])
				setFloat(&obs, "next_run", "seconds", item["next-run"])
				if config, ok := configRows["sync/"+id]; ok {
					setFloat(&obs, "schedule_configured", "boolean", boolToInt(rawString(config, "schedule") != ""))
					setString(&obs, "sync_direction", config["sync-direction"])
				}
				merge(batch, obs)
				d.add("sync_job", map[string]string{"id": id, "store": SafeText(rawString(item, "store"))})
			}
			return nil
		})
	}
	if c.cfg.Collectors.VerifyJobs {
		_ = run("verify_jobs", func() error {
			var runtime []any
			if err := c.client.GetJSON(ctx, "/admin/verify", &runtime); err != nil {
				return err
			}
			for _, item := range rows(runtime) {
				id := rawString(item, "id")
				if id == "" {
					continue
				}
				obs := contract.NewObservation("verify_job", id, id)
				obs.Status = rawString(item, "last-run-state")
				setString(&obs, "store", item["store"])
				setFloat(&obs, "last_run_endtime", "seconds", item["last-run-endtime"])
				setFloat(&obs, "next_run", "seconds", item["next-run"])
				if config, ok := configRows["verify/"+id]; ok {
					setFloat(&obs, "schedule_configured", "boolean", boolToInt(rawString(config, "schedule") != ""))
					setFloat(&obs, "max_depth", "count", config["max-depth"])
				}
				merge(batch, obs)
				d.add("verify_job", map[string]string{"id": id, "store": SafeText(rawString(item, "store"))})
			}
			return nil
		})
	}
}

func (c *Collector) collectRemotes(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector) {
	_ = run("remotes", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/config/remote", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			name := rawString(item, "name")
			if name == "" {
				continue
			}
			obs := contract.NewObservation("remote", name, name)
			setString(&obs, "host", item["host"])
			setString(&obs, "fingerprint", item["fingerprint"])
			setFloat(&obs, "port", "count", item["port"])
			merge(batch, obs)
			d.add("remote", map[string]string{"id": name, "name": name, "host": SafeText(rawString(item, "host"))})
		}
		return nil
	})
}

func (c *Collector) collectNodeDetails(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector, node string) {
	name := node
	if c.cfg.Collectors.NodeStatus {
		_ = run("node_status_"+name, func() error {
			var doc map[string]any
			if err := c.client.GetCachedJSON(ctx, "/nodes/"+pathSegment(name)+"/status", &doc); err != nil {
				return err
			}
			obs := contract.NewObservation("node", name, name)
			setFloat(&obs, "uptime_seconds", "seconds", doc["uptime"])
			setFloat(&obs, "cpu_usage", "percent", doc["cpu"])
			setFloat(&obs, "io_wait", "percent", doc["wait"])
			cpuInfo := asMap(doc["cpuinfo"])
			setFloat(&obs, "cpus_total", "count", cpuInfo["cpus"])
			setFloat(&obs, "sockets_total", "count", cpuInfo["sockets"])
			setString(&obs, "cpu_model", cpuInfo["model"])
			memory := asMap(doc["memory"])
			setFloat(&obs, "memory_total_bytes", "bytes", memory["total"])
			setFloat(&obs, "memory_used_bytes", "bytes", memory["used"])
			setFloat(&obs, "memory_free_bytes", "bytes", memory["free"])
			swap := asMap(doc["swap"])
			setFloat(&obs, "swap_total_bytes", "bytes", swap["total"])
			setFloat(&obs, "swap_used_bytes", "bytes", swap["used"])
			root := asMap(doc["root"])
			setFloat(&obs, "root_total_bytes", "bytes", root["total"])
			setFloat(&obs, "root_used_bytes", "bytes", root["used"])
			boot := asMap(doc["boot-info"])
			setFloat(&obs, "secureboot", "boolean", boot["secureboot"])
			kernel := asMap(doc["current-kernel"])
			setString(&obs, "kernel_release", kernel["release"])
			for index, load := range asSlice(doc["loadavg"]) {
				setFloat(&obs, "load_average_"+strconv.Itoa(index+1)+"m", "load", load)
			}
			merge(batch, obs)
			return nil
		})
	}
	if c.cfg.Collectors.Disks {
		_ = run("disks_"+name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/disks/list", &list); err != nil {
				return err
			}
			for _, item := range rows(list) {
				diskName := rawString(item, "name", "devpath")
				if diskName == "" {
					continue
				}
				fullID := name + "/" + diskName
				obs := contract.NewObservation("disk", fullID, diskName)
				obs.SetLabel("node", name)
				setFloat(&obs, "size_bytes", "bytes", item["size"])
				setFloat(&obs, "rpm", "count", item["rpm"])
				setFloat(&obs, "wearout", "percent", item["wearout"])
				setString(&obs, "disk_type", item["disk-type"])
				merge(batch, obs)
				d.add("node_disk", map[string]string{
					"id": fullID, "node": name, "name": diskName,
					"devpath": SafeText(rawString(item, "devpath")),
					"status":  SafeText(rawString(item, "status")),
				})
			}
			return nil
		})
		_ = run("zfs_"+name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/disks/zfs", &list); err != nil {
				return err
			}
			for _, item := range rows(list) {
				pool := rawString(item, "name")
				if pool == "" {
					continue
				}
				obs := contract.NewObservation("disk", name+"/zfs/"+pool, pool)
				obs.SetLabel("node", name)
				setString(&obs, "health", item["health"])
				setFloat(&obs, "size_bytes", "bytes", item["size"])
				setFloat(&obs, "free_bytes", "bytes", item["free"])
				setFloat(&obs, "allocated_bytes", "bytes", item["alloc"])
				merge(batch, obs)
			}
			return nil
		})
	}
	if c.cfg.Collectors.Network {
		_ = run("network_"+name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/network", &list); err != nil {
				return err
			}
			for _, item := range rows(list) {
				iface := rawString(item, "name")
				if iface == "" {
					continue
				}
				obs := contract.NewObservation("interface", name+"/"+iface, iface)
				obs.SetLabel("node", name)
				setFloat(&obs, "active", "boolean", item["active"])
				setFloat(&obs, "autostart", "boolean", item["autostart"])
				setFloat(&obs, "mtu", "count", item["mtu"])
				setString(&obs, "method", item["method"])
				setString(&obs, "type", item["type"])
				merge(batch, obs)
			}
			return nil
		})
	}
	if c.cfg.Collectors.Services {
		_ = run("services_"+name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/services", &list); err != nil {
				return err
			}
			for _, item := range rows(list) {
				service := rawString(item, "service", "name")
				if service == "" {
					continue
				}
				obs := contract.NewObservation("service", name+"/"+service, service)
				obs.SetLabel("node", name)
				obs.Status = rawString(item, "state")
				setFloat(&obs, "state_code", "enum", stateCode(obs.Status))
				setString(&obs, "description", item["desc"])
				merge(batch, obs)
			}
			return nil
		})
	}
	if c.cfg.Collectors.Config {
		_ = run("node_config_"+name, func() error {
			var doc map[string]any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/config", &doc); err != nil {
				return err
			}
			obs := contract.NewObservation("node", name, name)
			setFloat(&obs, "config_keys_total", "count", len(doc))
			setFloat(&obs, "task_log_max_days", "days", doc["task-log-max-days"])
			setFloat(&obs, "acme_domains_configured", "count", countPrefixed(doc, "acmedomain"))
			merge(batch, obs)
			return nil
		})
	}
	if c.cfg.Collectors.Subscription {
		_ = run("subscription_"+name, func() error {
			var doc map[string]any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/subscription", &doc); err != nil {
				return err
			}
			obs := contract.NewObservation("node", name, name)
			setString(&obs, "subscription_status", doc["status"])
			setString(&obs, "subscription_product", doc["productname"])
			setFloat(&obs, "subscription_status_code", "enum", stateCode(rawString(doc, "status")))
			setFloat(&obs, "subscription_checktime", "seconds", doc["checktime"])
			setFloat(&obs, "subscription_nextduedate", "seconds", doc["nextduedate"])
			merge(batch, obs)
			return nil
		})
	}
	if c.cfg.Collectors.Certificates {
		_ = run("certificates_"+name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, "/nodes/"+pathSegment(name)+"/certificates/info", &list); err != nil {
				return err
			}
			for _, item := range rows(list) {
				filename := rawString(item, "filename")
				if filename == "" {
					continue
				}
				obs := contract.NewObservation("certificate", name+"/"+filename, filename)
				obs.SetLabel("node", name)
				setString(&obs, "issuer", item["issuer"])
				setString(&obs, "subject", item["subject"])
				setFloat(&obs, "public_key_bits", "count", item["public-key-bits"])
				setFloat(&obs, "not_before", "seconds", item["notbefore"])
				setFloat(&obs, "not_after", "seconds", item["notafter"])
				merge(batch, obs)
			}
			return nil
		})
	}
}

func (c *Collector) collectTape(ctx context.Context, batch *contract.Batch, run runFunc, d *discoveryCollector) {
	_ = run("tape_drives", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/tape/drive", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			drive := rawString(item, "name")
			if drive == "" {
				continue
			}
			obs := contract.NewObservation("tape_drive", drive, drive)
			obs.Status = rawString(item, "state")
			setString(&obs, "model", item["model"])
			setString(&obs, "vendor", item["vendor"])
			setString(&obs, "serial", item["serial"])
			setString(&obs, "changer", item["changer"])
			merge(batch, obs)
			d.add("tape_drive", map[string]string{"id": drive, "name": drive, "state": SafeText(obs.Status)})
		}
		return nil
	})
	_ = run("tape_media", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/tape/media/list", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			uuid := rawString(item, "uuid")
			if uuid == "" {
				continue
			}
			obs := contract.NewObservation("tape_media", uuid, rawString(item, "label-text"))
			obs.Status = rawString(item, "status")
			setString(&obs, "pool", item["pool"])
			setString(&obs, "label_text", item["label-text"])
			setFloat(&obs, "bytes_used", "bytes", item["bytes-used"])
			setFloat(&obs, "ctime", "seconds", item["ctime"])
			setFloat(&obs, "expired", "boolean", item["expired"])
			merge(batch, obs)
			d.add("tape_media", map[string]string{
				"id": uuid, "uuid": uuid, "pool": SafeText(rawString(item, "pool")),
				"status": SafeText(obs.Status),
			})
		}
		return nil
	})
	_ = run("tape_pools", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/config/media-pool", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			pool := rawString(item, "name")
			if pool == "" {
				continue
			}
			obs := contract.NewObservation("tape_pool", pool, pool)
			setString(&obs, "allocation", item["allocation"])
			setFloat(&obs, "encryption_configured", "boolean", boolToInt(rawString(item, "encrypt") != ""))
			setString(&obs, "notify_user", item["notify-user"])
			merge(batch, obs)
		}
		return nil
	})
	_ = run("tape_jobs", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/tape/backup", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			id := rawString(item, "id")
			if id == "" {
				continue
			}
			obs := contract.NewObservation("tape_job", id, id)
			obs.Status = rawString(item, "last-run-state")
			setString(&obs, "store", item["store"])
			setString(&obs, "pool", item["pool"])
			setString(&obs, "drive", item["drive"])
			setFloat(&obs, "last_run_endtime", "seconds", item["last-run-endtime"])
			setFloat(&obs, "next_run", "seconds", item["next-run"])
			merge(batch, obs)
		}
		return nil
	})
	_ = run("tape_changers", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/tape/changer", &list); err != nil {
			return err
		}
		for _, item := range rows(list) {
			name := rawString(item, "name")
			if name == "" {
				continue
			}
			obs := contract.NewObservation("tape_changer", name, name)
			setString(&obs, "model", item["model"])
			setString(&obs, "vendor", item["vendor"])
			setString(&obs, "serial", item["serial"])
			merge(batch, obs)
		}
		return nil
	})
}

func namespaceOrRoot(namespace string) string {
	if namespace == "" {
		return "root"
	}
	return namespace
}

func pathSegment(value string) string { return url.PathEscape(value) }

func countPrefixed(doc map[string]any, prefix string) int {
	count := 0
	for key, value := range doc {
		if strings.HasPrefix(key, prefix) && rawString(value) != "" {
			count++
		}
	}
	return count
}

func stateCode(state string) int {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "running", "online", "active", "ok", "enabled", "healthy", "loaded", "good":
		return 1
	case "stopped", "offline", "inactive", "disabled", "failed", "error", "unhealthy":
		return 2
	case "unknown", "":
		return 0
	default:
		return 3
	}
}
