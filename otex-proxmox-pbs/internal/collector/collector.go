// Package collector turns Proxmox Backup Server API responses into the
// versioned OTEX data contract. Every endpoint is independent: a partial
// failure is recorded as telemetry and never discards data from other
// endpoints.
package collector

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/client"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
)

// Collector coordinates all PBS collectors.
type Collector struct {
	client   *client.Client
	cfg      config.Config
	logger   *slog.Logger
	hostName string

	datastoreInclude *regexp.Regexp
	datastoreExclude *regexp.Regexp
	nodeInclude      *regexp.Regexp
	nodeExclude      *regexp.Regexp
}

// New creates a collector.
func New(cfg config.Config, api *client.Client, logger *slog.Logger) *Collector {
	if logger == nil {
		logger = slog.Default()
	}
	return &Collector{
		client:           api,
		cfg:              cfg,
		logger:           logger,
		hostName:         cfg.HostName,
		datastoreInclude: compileOrNil(cfg.Filters.DatastoreInclude),
		datastoreExclude: compileOrNil(cfg.Filters.DatastoreExclude),
		nodeInclude:      compileOrNil(cfg.Filters.NodeInclude),
		nodeExclude:      compileOrNil(cfg.Filters.NodeExclude),
	}
}

func compileOrNil(pattern string) *regexp.Regexp {
	if pattern == "" {
		return nil
	}
	compiled, err := regexp.Compile(pattern)
	if err != nil {
		return nil
	}
	return compiled
}

// runFunc executes one independently traced collector.
type runFunc func(name string, fn func() error) error

// Collect runs every enabled collector and returns a validated batch. Each
// collector emits an instrumentation span; failures are degraded, not fatal.
func (c *Collector) Collect(ctx context.Context) (contract.Batch, error) {
	batch := contract.NewBatch()
	server := contract.NewObservation("server", "server", c.hostName)
	batch.Observations = append(batch.Observations, server)

	var failures []string
	addFailure := func(name string, err error) {
		if err == nil {
			return
		}
		failures = append(failures, fmt.Sprintf("%s: %s", name, RedactText(err.Error())))
		c.logger.Warn("collector failed", "collector", name, "error", RedactText(err.Error()))
	}

	traceID := traceIDFor(c.hostName, batch.TimestampNS)
	run := func(name string, fn func() error) error {
		start := time.Now()
		err := fn()
		batch.AddTrace(newSpan(traceID, name, start, time.Now(), err))
		addFailure(name, err)
		return err
	}

	pingErr := run("ping", func() error { return c.client.Ping(ctx) })
	server.Set("api_available", contract.TypeGauge, "boolean", boolToInt(pingErr == nil))
	server.Set("credential_source", contract.TypeInfo, "string", c.cfg.Auth.Source())
	server.Set("credential_present", contract.TypeGauge, "boolean", boolToInt(c.client.HasToken()))

	c.collectVersion(ctx, &batch, run)
	c.collectStatusUsage(ctx, &batch, run)

	datastores := c.collectDatastores(ctx, &batch, run)
	nodes := c.collectNodes(ctx, &batch, run)
	c.collectTasks(ctx, &batch, run, nodes)
	c.collectAccess(ctx, &batch, run)
	c.collectGlobalConfig(ctx, &batch, run)
	c.collectExtended(ctx, &batch, run, datastores, nodes)

	serverObs := findObservation(&batch, "server", "server")
	serverObs.Set("collector_failures", contract.TypeGauge, "count", len(failures))
	serverObs.Set("endpoint_failures", contract.TypeGauge, "count", len(failures))
	serverObs.Set("api_error", contract.TypeInfo, "string", RedactText(strings.Join(failures, " | ")))
	serverObs.Status = "ok"
	if len(failures) > 0 {
		serverObs.Status = "degraded"
		serverObs.Error = RedactText(strings.Join(failures, " | "))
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
		span.StatusMessage = truncateText(RedactText(err.Error()), 300)
	}
	span.SetAttribute("collector", name)
	span.SetAttribute("contract", contract.ContractVersion)
	return span
}

func (c *Collector) collectVersion(ctx context.Context, batch *contract.Batch, run runFunc) {
	if !c.cfg.Collectors.Version {
		return
	}
	_ = run("version", func() error {
		var doc map[string]any
		if err := c.client.GetCachedJSON(ctx, "/version", &doc); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setString(server, "pbs_version", doc["version"])
		setString(server, "pbs_release", doc["release"])
		setString(server, "pbs_repoid", doc["repoid"])
		return nil
	})
}

func (c *Collector) collectStatusUsage(ctx context.Context, batch *contract.Batch, run runFunc) {
	if !c.cfg.Collectors.Metrics {
		return
	}
	_ = run("status_datastore_usage", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/status/datastore-usage", &list); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		var used, available float64
		for _, item := range rows(list) {
			if name, ok := item["store"].(string); ok && !c.allowedDatastore(name) {
				continue
			}
			used += asFloatOrZero(item["used"])
			available += asFloatOrZero(item["avail"])
		}
		setFloat(server, "datastore_usage_used_bytes", "bytes", used)
		setFloat(server, "datastore_usage_available_bytes", "bytes", available)
		return nil
	})
	_ = run("status_metrics", func() error {
		var doc map[string]any
		if err := c.client.GetJSON(ctx, "/status/metrics", &doc); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setFloat(server, "status_metrics_sections", "count", len(doc))
		flatten := map[string]float64{}
		for section, value := range doc {
			flattenNumeric("status_"+section, value, flatten, 0, 40)
		}
		for name, value := range flatten {
			setFloat(server, name, "number", value)
		}
		return nil
	})
}

func (c *Collector) collectDatastores(ctx context.Context, batch *contract.Batch, run runFunc) []string {
	if !c.cfg.Collectors.Datastores {
		return nil
	}
	var names []string
	_ = run("datastores", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/admin/datastore", &list); err != nil {
			return err
		}
		var discovery []map[string]string
		limit := c.cfg.Collectors.MaxDatastores
		for _, item := range rows(list) {
			if len(names) >= limit {
				break
			}
			name := rawString(item, "store")
			if name == "" || !c.allowedDatastore(name) {
				continue
			}
			names = append(names, name)
			obs := contract.NewObservation("datastore", name, name)
			obs.Status = rawString(item, "mount-status")
			setString(&obs, "backend_type", item["backend-type"])
			setString(&obs, "maintenance", item["maintenance"])
			merge(batch, obs)
			discovery = append(discovery, map[string]string{
				"id": name, "name": name,
				"backend_type": SafeText(rawString(item, "backend-type")),
				"mount_status": SafeText(rawString(item, "mount-status")),
			})
		}
		batch.AddDiscovery("datastore", discovery)
		return nil
	})
	if !c.cfg.Collectors.DatastoreStatus {
		return names
	}
	for _, name := range names {
		store := name
		_ = run("datastore_status_"+store, func() error {
			var doc map[string]any
			if err := c.client.GetCachedJSON(ctx, "/admin/datastore/"+pathSegment(store)+"/status", &doc); err != nil {
				return err
			}
			obs := contract.NewObservation("datastore", store, store)
			setFloat(&obs, "total_bytes", "bytes", doc["total"])
			setFloat(&obs, "used_bytes", "bytes", doc["used"])
			setFloat(&obs, "available_bytes", "bytes", doc["avail"])
			setString(&obs, "backend_type", doc["backend-type"])
			counts := asMap(doc["counts"])
			for _, kind := range []string{"vm", "ct", "host", "other"} {
				entry := asMap(counts[kind])
				setFloat(&obs, sanitizeMetricName("groups_"+kind), "count", entry["groups"])
				setFloat(&obs, sanitizeMetricName("snapshots_"+kind), "count", entry["snapshots"])
			}
			gcStatus := asMap(doc["gc-status"])
			setFloat(&obs, "gc_disk_bytes", "bytes", gcStatus["disk-bytes"])
			setFloat(&obs, "gc_upid_available", "boolean", boolToInt(rawString(gcStatus, "upid") != ""))
			merge(batch, obs)
			return nil
		})
	}
	return names
}

func (c *Collector) collectNodes(ctx context.Context, batch *contract.Batch, run runFunc) []string {
	if !c.cfg.Collectors.Nodes {
		return nil
	}
	var names []string
	_ = run("nodes", func() error {
		var raw any
		if err := c.client.GetJSON(ctx, "/nodes", &raw); err != nil {
			return err
		}
		items := rows(raw)
		if len(items) == 0 {
			if asMap(raw)["node"] != nil {
				items = []map[string]any{asMap(raw)}
			}
		}
		var discovery []map[string]string
		for _, item := range items {
			if len(names) >= c.cfg.Collectors.MaxDatastores {
				break
			}
			name := rawString(item, "node", "name")
			if name == "" || !c.allowedNode(name) {
				continue
			}
			names = append(names, name)
			obs := contract.NewObservation("node", name, name)
			obs.Status = rawString(item, "status")
			setFloat(&obs, "online", "boolean", boolToInt(obs.Status == "online" || obs.Status == ""))
			merge(batch, obs)
			discovery = append(discovery, map[string]string{"id": name, "name": name, "status": SafeText(obs.Status)})
		}
		batch.AddDiscovery("node", discovery)
		return nil
	})
	return names
}

func (c *Collector) collectTasks(ctx context.Context, batch *contract.Batch, run runFunc, nodes []string) {
	if !c.cfg.Collectors.Tasks {
		return
	}
	var discovery []map[string]string
	for _, node := range nodes {
		name := node
		_ = run("tasks_"+name, func() error {
			var list []any
			path := "/nodes/" + pathSegment(name) + "/tasks?limit=" + strconv.Itoa(c.cfg.Collectors.MaxTasks)
			if err := c.client.GetJSON(ctx, path, &list); err != nil {
				return err
			}
			limit := c.cfg.Collectors.MaxTasks - len(discovery)
			for _, item := range rows(list) {
				if limit <= 0 {
					break
				}
				limit--
				upid := rawString(item, "upid")
				if upid == "" {
					continue
				}
				obs := contract.NewObservation("task", upid, rawString(item, "worker_type", "type"))
				obs.Status = rawString(item, "status")
				setFloat(&obs, "start_time", "seconds", item["starttime"])
				setFloat(&obs, "end_time", "seconds", item["endtime"])
				setFloat(&obs, "pid", "count", item["pid"])
				setFloat(&obs, "pstart", "count", item["pstart"])
				merge(batch, obs)
				discovery = append(discovery, map[string]string{
					"id": upid, "node": name,
					"type":   SafeText(rawString(item, "worker_type", "type")),
					"status": SafeText(obs.Status),
				})
			}
			return nil
		})
	}
	batch.AddDiscovery("task", discovery)
}

func (c *Collector) collectAccess(ctx context.Context, batch *contract.Batch, run runFunc) {
	if !c.cfg.Collectors.Access {
		return
	}
	_ = run("access_users", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/access/users", &list); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setFloat(server, "users_total", "count", len(list))
		for _, item := range rows(list) {
			userid := rawString(item, "userid")
			if userid == "" {
				continue
			}
			obs := contract.NewObservation("user_metadata", userid, userid)
			setFloat(&obs, "enabled", "boolean", item["enable"])
			setFloat(&obs, "expire", "seconds", item["expire"])
			merge(batch, obs)
		}
		return nil
	})
	_ = run("access_roles", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/access/roles", &list); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setFloat(server, "roles_total", "count", len(list))
		for _, item := range rows(list) {
			role := rawString(item, "roleid")
			if role == "" {
				continue
			}
			obs := contract.NewObservation("role", role, role)
			setFloat(&obs, "privileges_total", "count", len(asSlice(item["privs"])))
			merge(batch, obs)
		}
		return nil
	})
	_ = run("access_acl", func() error {
		var list []any
		if err := c.client.GetJSON(ctx, "/access/acl", &list); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setFloat(server, "acl_entries_total", "count", len(list))
		return nil
	})
}

func (c *Collector) collectGlobalConfig(ctx context.Context, batch *contract.Batch, run runFunc) {
	if !c.cfg.Collectors.Config {
		return
	}
	_ = run("config_global", func() error {
		var doc any
		if err := c.client.GetJSON(ctx, "/config", &doc); err != nil {
			return err
		}
		server := findObservation(batch, "server", "server")
		setFloat(server, "config_sections_total", "count", len(asMap(doc)))
		return nil
	})
	sections := []struct {
		name string
		path string
	}{
		{"datastores", "/config/datastore"},
		{"remotes", "/config/remote"},
		{"sync_jobs", "/config/sync"},
		{"verify_jobs", "/config/verify"},
		{"tape_jobs", "/config/tape-backup-job"},
		{"changers", "/config/changer"},
		{"drives", "/config/drive"},
		{"media_pools", "/config/media-pool"},
		{"metric_servers", "/config/metrics"},
	}
	for _, section := range sections {
		entry := section
		_ = run("config_"+entry.name, func() error {
			var list []any
			if err := c.client.GetJSON(ctx, entry.path, &list); err != nil {
				return err
			}
			server := findObservation(batch, "server", "server")
			setFloat(server, "config_"+entry.name+"_total", "count", len(list))
			return nil
		})
	}
}

func (c *Collector) allowedDatastore(name string) bool {
	return matchesFilters(name, c.datastoreInclude, c.datastoreExclude)
}

func (c *Collector) allowedNode(name string) bool {
	return matchesFilters(name, c.nodeInclude, c.nodeExclude)
}

func matchesFilters(value string, include, exclude *regexp.Regexp) bool {
	if include != nil && !include.MatchString(value) {
		return false
	}
	if exclude != nil && exclude.MatchString(value) {
		return false
	}
	return true
}

// RedactText removes credential material and control characters from text.
func RedactText(value string) string {
	value = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, value)
	return client.Redact(strings.TrimSpace(value))
}

// SafeText is the canonical sanitizer for labels, discoveries and info metrics.
func SafeText(value string) string {
	return truncateText(RedactText(value), 512)
}

func truncateText(value string, max int) string {
	if len(value) <= max {
		return value
	}
	return value[:max] + "..."
}

func findObservation(batch *contract.Batch, entity, id string) *contract.Observation {
	for i := range batch.Observations {
		if batch.Observations[i].Entity == entity && batch.Observations[i].ID == id {
			return &batch.Observations[i]
		}
	}
	return nil
}

func merge(batch *contract.Batch, obs contract.Observation) { batch.MergeObservation(obs) }

func setString(obs *contract.Observation, name string, value any) {
	if obs == nil {
		return
	}
	if text := SafeText(rawString(value)); text != "" {
		obs.Set(name, contract.TypeInfo, "string", text)
	}
}

func setFloat(obs *contract.Observation, name, unit string, value any) {
	if obs == nil {
		return
	}
	if number, ok := asFloat(value); ok && !math.IsNaN(number) && !math.IsInf(number, 0) {
		obs.Set(sanitizeMetricName(name), contract.TypeGauge, unit, number)
	}
}

func rawString(value any, keys ...string) string {
	if len(keys) > 0 {
		if object, ok := value.(map[string]any); ok {
			for _, key := range keys {
				if text, ok := object[key].(string); ok {
					return text
				}
			}
		}
		return ""
	}
	switch typed := value.(type) {
	case string:
		return typed
	case bool:
		return strconv.FormatBool(typed)
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64)
	case int:
		return strconv.Itoa(typed)
	case int64:
		return strconv.FormatInt(typed, 10)
	default:
		return ""
	}
}

func asMap(value any) map[string]any {
	if object, ok := value.(map[string]any); ok {
		return object
	}
	return map[string]any{}
}

func asSlice(value any) []any {
	if list, ok := value.([]any); ok {
		return list
	}
	return nil
}

func rows(value any) []map[string]any {
	list := asSlice(value)
	out := make([]map[string]any, 0, len(list))
	for _, item := range list {
		if object, ok := item.(map[string]any); ok {
			out = append(out, object)
		}
	}
	return out
}

func asFloat(value any) (float64, bool) {
	return contract.Float(value)
}

func asFloatOrZero(value any) float64 {
	number, _ := asFloat(value)
	if math.IsNaN(number) || math.IsInf(number, 0) {
		return 0
	}
	return number
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

var metricNamePattern = regexp.MustCompile(`[^a-z0-9_]+`)

func sanitizeMetricName(value string) string {
	name := metricNamePattern.ReplaceAllString(strings.ToLower(value), "_")
	name = strings.Trim(name, "_")
	if name == "" {
		return "unknown"
	}
	if name[0] >= '0' && name[0] <= '9' {
		return "m_" + name
	}
	return name
}

func flattenNumeric(prefix string, value any, out map[string]float64, depth int, max int) {
	if depth > 4 || len(out) >= max {
		return
	}
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			lower := strings.ToLower(key)
			if strings.Contains(lower, "key") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "password") || strings.Contains(lower, "signature") {
				continue
			}
			flattenNumeric(prefix+"_"+key, child, out, depth+1, max)
		}
	case []any:
		for index, child := range typed {
			flattenNumeric(prefix+"_"+strconv.Itoa(index), child, out, depth+1, max)
		}
	default:
		if number, ok := asFloat(value); ok && !math.IsNaN(number) && !math.IsInf(number, 0) {
			name := sanitizeMetricName(prefix)
			if _, exists := out[name]; !exists {
				out[name] = number
			}
		}
	}
}
