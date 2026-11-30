// Package collector turns Podman API responses into the versioned OTEX data
// contract. Every endpoint is independent: a partial failure is recorded as
// telemetry and never discards data already collected from other endpoints.
package collector

import (
	"context"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/otex/otex-podman/internal/client"
	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

// Collector coordinates all Podman collectors.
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

// Collect runs every enabled collector and returns a validated batch.
func (c *Collector) Collect(ctx context.Context) (contract.Batch, error) {
	batch := contract.NewBatch()
	host := contract.NewObservation("host", "host", c.hostName)
	batch.Observations = append(batch.Observations, host)

	var failures []string
	addFailure := func(name string, err error) {
		if err == nil {
			return
		}
		message := fmt.Sprintf("%s: %v", name, err)
		failures = append(failures, message)
		c.logger.Warn("collector failed", "collector", name, "error", err.Error())
	}

	// Availability is measured independently of resource collectors.
	pingErr := c.client.Ping(ctx)
	if pingErr != nil {
		addFailure("ping", pingErr)
	}
	host.Set("api_available", contract.TypeGauge, "boolean", boolToInt(pingErr == nil))
	host.Set("api_error", contract.TypeInfo, "string", errorText(pingErr))

	if c.cfg.Collectors.Info {
		addFailure("info", c.collectInfo(ctx, &batch))
	}
	if c.cfg.Collectors.HostProc {
		c.collectHostProc(&batch)
	}
	if c.cfg.Collectors.SystemDF {
		addFailure("system_df", c.collectSystemDF(ctx, &batch))
	}

	containerRows := []map[string]string{}
	if c.cfg.Collectors.Containers {
		var err error
		containerRows, err = c.collectContainers(ctx, &batch)
		addFailure("containers", err)
	}
	if c.cfg.Collectors.Inspect && len(containerRows) > 0 {
		addFailure("inspect", c.collectInspect(ctx, &batch, containerRows))
	}
	if c.cfg.Collectors.Stats {
		addFailure("stats", c.collectStats(ctx, &batch))
	}
	if c.cfg.Collectors.Pods {
		addFailure("pods", c.collectPods(ctx, &batch))
	}
	if c.cfg.Collectors.Images {
		addFailure("images", c.collectImages(ctx, &batch))
	}
	if c.cfg.Collectors.Volumes {
		addFailure("volumes", c.collectVolumes(ctx, &batch))
	}
	if c.cfg.Collectors.Networks {
		addFailure("networks", c.collectNetworks(ctx, &batch))
	}

	hostObs := findObservation(&batch, "host", "host")
	hostObs.Set("endpoint_failures", contract.TypeGauge, "count", len(failures))
	hostObs.Set("api_error", contract.TypeInfo, "string", strings.Join(failures, " | "))
	hostObs.Status = "ok"
	if len(failures) > 0 {
		hostObs.Status = "degraded"
		hostObs.Error = strings.Join(failures, " | ")
	}
	for i := range batch.Observations {
		batch.Observations[i].SetLabel("context", c.hostName)
	}
	if err := batch.Validate(); err != nil {
		return batch, fmt.Errorf("generated invalid batch: %w", err)
	}
	return batch, nil
}

func (c *Collector) collectInfo(ctx context.Context, batch *contract.Batch) error {
	var doc map[string]any
	if err := c.client.GetJSON(ctx, "/info", &doc); err != nil {
		return err
	}
	host := findObservation(batch, "host", "host")
	version := asMap(doc["version"])
	hostInfo := asMap(doc["host"])
	store := asMap(doc["store"])
	containerStore := asMap(store["containerStore"])
	imageStore := asMap(store["imageStore"])
	cpuUtil := asMap(hostInfo["cpuUtilization"])

	setString(host, "podman_version", version["Version"])
	setString(host, "podman_api_version", version["APIVersion"])
	setString(host, "os_name", version["Os"])
	setString(host, "os_arch", version["OsArch"])
	setString(host, "graph_driver", store["graphDriverName"])
	setFloat(host, "cpus_total", "count", asFloat(hostInfo["cpus"]))
	setFloat(host, "cpu_user_percent", "percent", asFloat(cpuUtil["userPercent"]))
	setFloat(host, "cpu_system_percent", "percent", asFloat(cpuUtil["systemPercent"]))
	setFloat(host, "cpu_idle_percent", "percent", asFloat(cpuUtil["idlePercent"]))
	setFloat(host, "memory_total_bytes", "bytes", asFloat(hostInfo["memTotal"]))
	setFloat(host, "memory_free_bytes", "bytes", asFloat(hostInfo["memFree"]))
	setFloat(host, "swap_total_bytes", "bytes", asFloat(hostInfo["swapTotal"]))
	setFloat(host, "swap_free_bytes", "bytes", asFloat(hostInfo["swapFree"]))
	setFloat(host, "containers_total", "count", asFloat(containerStore["number"]))
	setFloat(host, "containers_running", "count", asFloat(containerStore["running"]))
	setFloat(host, "containers_paused", "count", asFloat(containerStore["paused"]))
	setFloat(host, "containers_stopped", "count", asFloat(containerStore["stopped"]))
	setFloat(host, "images_total", "count", asFloat(imageStore["number"]))
	setFloat(host, "storage_total_bytes", "bytes", asFloat(store["graphRootAllocated"]))
	setFloat(host, "storage_used_bytes", "bytes", asFloat(store["graphRootUsed"]))

	memTotal := asFloat(hostInfo["memTotal"])
	memFree := asFloat(hostInfo["memFree"])
	if memTotal > 0 {
		setFloat(host, "memory_used_bytes", "bytes", memTotal-memFree)
		setFloat(host, "memory_used_percent", "percent", (memTotal-memFree)/memTotal*100)
	}
	swapTotal := asFloat(hostInfo["swapTotal"])
	swapFree := asFloat(hostInfo["swapFree"])
	if swapTotal > 0 {
		setFloat(host, "swap_used_bytes", "bytes", swapTotal-swapFree)
	}
	return nil
}

func (c *Collector) collectHostProc(batch *contract.Batch) {
	host := findObservation(batch, "host", "host")
	data, err := os.ReadFile("/proc/loadavg")
	if err == nil {
		fields := strings.Fields(string(data))
		if len(fields) >= 3 {
			for i, name := range []string{"load_average_1m", "load_average_5m", "load_average_15m"} {
				if value, parseErr := strconv.ParseFloat(fields[i], 64); parseErr == nil {
					setFloat(host, name, "load", value)
				}
			}
		}
	}
	data, err = os.ReadFile("/proc/uptime")
	if err == nil {
		fields := strings.Fields(string(data))
		if len(fields) > 0 {
			if value, parseErr := strconv.ParseFloat(fields[0], 64); parseErr == nil {
				setFloat(host, "uptime_seconds", "seconds", value)
			}
		}
	}
}

func (c *Collector) collectSystemDF(ctx context.Context, batch *contract.Batch) error {
	var doc map[string]any
	if err := c.client.GetCachedJSON(ctx, "/system/df", &doc); err != nil {
		return err
	}
	host := findObservation(batch, "host", "host")
	setFloat(host, "images_size_bytes", "bytes", asFloat(doc["ImagesSize"]))
	setFloat(host, "images_total", "count", asFloat(doc["Images"]))
	setFloat(host, "containers_total", "count", asFloat(doc["Containers"]))
	setFloat(host, "volumes_total", "count", asFloat(doc["Volumes"]))
	if layers := asArray(doc["Layers"]); len(layers) > 0 {
		setFloat(host, "layers_total", "count", float64(len(layers)))
	}
	return nil
}

func (c *Collector) collectContainers(ctx context.Context, batch *contract.Batch) ([]map[string]string, error) {
	var items []map[string]any
	if err := c.client.GetJSON(ctx, "/containers/json?all=true", &items); err != nil {
		return nil, err
	}
	include, err := compileInclude(c.cfg.Filters.ContainerNameInclude)
	if err != nil {
		return nil, err
	}
	exclude, err := compileExclude(c.cfg.Filters.ContainerNameExclude)
	if err != nil {
		return nil, err
	}

	rows := make([]map[string]string, 0, len(items))
	for _, item := range items {
		id := asString(item["Id"])
		name := firstString(item["Names"], id)
		if id == "" || !include.MatchString(name) || (exclude != nil && exclude.MatchString(name)) {
			continue
		}
		podID := asString(item["Pod"])
		podName := asString(item["PodName"])
		obs := contract.NewObservation("container", id, name)
		obs.Status = asString(item["State"])
		obs.SetLabel("image", asString(item["Image"]))
		obs.SetLabel("pod_id", podID)
		obs.SetLabel("pod_name", podName)
		obs.Set("state_code", contract.TypeGauge, "enum", stateCode(obs.Status))
		setFloat(&obs, "exit_code", "count", asFloat(item["ExitCode"]))
		setFloat(&obs, "restarts", "count", asFloat(item["Restarts"]))
		setFloat(&obs, "created_timestamp", "seconds", asFloat(item["Created"]))
		setFloat(&obs, "started_at_timestamp", "seconds", asFloat(item["StartedAt"]))
		setBool(&obs, "exited", "boolean", asBool(item["Exited"]))
		setBool(&obs, "is_infra", "boolean", asBool(item["IsInfra"]))
		setFloat(&obs, "ports_total", "count", float64(len(asArray(item["Ports"]))))
		setFloat(&obs, "mounts_total", "count", float64(len(asArray(item["Mounts"]))))
		setFloat(&obs, "networks_total", "count", float64(len(asMap(item["Networks"]))))
		batch.MergeObservation(obs)

		rows = append(rows, map[string]string{
			"id": id, "name": name, "pod_id": podID, "pod_name": podName,
			"image": asString(item["Image"]), "state": obs.Status,
		})
	}
	batch.AddDiscovery("container", rows)
	return rows, nil
}

func (c *Collector) collectInspect(ctx context.Context, batch *contract.Batch, rows []map[string]string) error {
	limit := c.cfg.Collectors.InspectMax
	if limit <= 0 || limit > len(rows) {
		limit = len(rows)
	}
	var lastErr error
	mountRows := []map[string]string{}
	for _, row := range rows[:limit] {
		id := row["id"]
		var doc map[string]any
		path := "/containers/" + url.PathEscape(id) + "/json"
		if err := c.client.GetCachedJSON(ctx, path, &doc); err != nil {
			lastErr = err
			c.logger.Warn("container inspect failed", "container_id", id, "error", err.Error())
			continue
		}
		obs := contract.NewObservation("container", id, row["name"])
		state := asMap(doc["State"])
		health := asMap(state["Health"])
		hostConfig := asMap(doc["HostConfig"])
		restartPolicy := asMap(hostConfig["RestartPolicy"])
		networkSettings := asMap(doc["NetworkSettings"])

		obs.Status = asString(state["Status"])
		obs.Set("health_status_code", contract.TypeGauge, "enum", healthCode(asString(health["Status"])))
		setString(&obs, "health_status", health["Status"])
		setFloat(&obs, "health_failing_streak", "count", asFloat(health["FailingStreak"]))
		setString(&obs, "restart_policy", restartPolicy["Name"])
		setString(&obs, "runtime", hostConfig["Runtime"])
		setBool(&obs, "privileged", "boolean", asBool(hostConfig["Privileged"]))
		setFloat(&obs, "memory_limit_bytes", "bytes", asFloat(hostConfig["Memory"]))
		setFloat(&obs, "cpu_shares", "count", asFloat(hostConfig["CpuShares"]))
		setFloat(&obs, "inspect_ports_total", "count", float64(len(asMap(networkSettings["Ports"]))))
		batch.MergeObservation(obs)

		for _, mount := range asArray(doc["Mounts"]) {
			m := asMap(mount)
			destination := asString(m["Destination"])
			if destination == "" {
				continue
			}
			mountRows = append(mountRows, map[string]string{
				"container_id": id, "container_name": row["name"],
				"destination": destination, "type": asString(m["Type"]),
			})
		}
	}
	batch.AddDiscovery("mount", mountRows)
	return lastErr
}

func (c *Collector) collectStats(ctx context.Context, batch *contract.Batch) error {
	var doc map[string]any
	if err := c.client.GetJSON(ctx, "/containers/stats?stream=false", &doc); err != nil {
		return err
	}
	interfaceRows := []map[string]string{}
	for _, raw := range asArray(doc["Stats"]) {
		stat := asMap(raw)
		id := asString(stat["ContainerID"])
		if id == "" {
			continue
		}
		obs := contract.NewObservation("container", id, id)
		setFloat(&obs, "cpu_percent", "percent", asFloat(stat["AvgCPU"]))
		setFloat(&obs, "memory_usage_bytes", "bytes", asFloat(stat["MemUsage"]))
		setFloat(&obs, "memory_limit_bytes", "bytes", asFloat(stat["MemLimit"]))
		setFloat(&obs, "memory_percent", "percent", asFloat(stat["MemPerc"]))
		setFloat(&obs, "processes", "count", asFloat(stat["PIDs"]))
		setFloat(&obs, "uptime_seconds", "seconds", asFloat(stat["UpTime"])/1_000_000_000)
		setFloat(&obs, "block_input_bytes", "bytes", asFloat(stat["BlockInput"]))
		setFloat(&obs, "block_output_bytes", "bytes", asFloat(stat["BlockOutput"]))
		batch.MergeObservation(obs)

		var rxBytes, txBytes, rxErrors, txErrors, rxDropped, txDropped, rxPackets, txPackets float64
		for ifaceName, rawIface := range asMap(stat["Network"]) {
			iface := asMap(rawIface)
			r := asFloat(iface["RxBytes"])
			t := asFloat(iface["TxBytes"])
			rxBytes += r
			txBytes += t
			rxErrors += asFloat(iface["RxErrors"])
			txErrors += asFloat(iface["TxErrors"])
			rxDropped += asFloat(iface["RxDropped"])
			txDropped += asFloat(iface["TxDropped"])
			rxPackets += asFloat(iface["RxPackets"])
			txPackets += asFloat(iface["TxPackets"])

			netObs := contract.NewObservation("container_interface", id+"/"+ifaceName, ifaceName)
			netObs.SetLabel("container_id", id)
			netObs.Set("rx_bytes", contract.TypeGauge, "bytes", r)
			netObs.Set("tx_bytes", contract.TypeGauge, "bytes", t)
			netObs.Set("rx_errors", contract.TypeGauge, "count", asFloat(iface["RxErrors"]))
			netObs.Set("tx_errors", contract.TypeGauge, "count", asFloat(iface["TxErrors"]))
			netObs.Set("rx_dropped", contract.TypeGauge, "count", asFloat(iface["RxDropped"]))
			netObs.Set("tx_dropped", contract.TypeGauge, "count", asFloat(iface["TxDropped"]))
			batch.MergeObservation(netObs)
			interfaceRows = append(interfaceRows, map[string]string{
				"container_id": id, "interface": ifaceName,
			})
		}
		netTotal := contract.NewObservation("container", id, id)
		netTotal.Set("network_rx_bytes", contract.TypeGauge, "bytes", rxBytes)
		netTotal.Set("network_tx_bytes", contract.TypeGauge, "bytes", txBytes)
		netTotal.Set("network_rx_errors", contract.TypeGauge, "count", rxErrors)
		netTotal.Set("network_tx_errors", contract.TypeGauge, "count", txErrors)
		netTotal.Set("network_rx_dropped", contract.TypeGauge, "count", rxDropped)
		netTotal.Set("network_tx_dropped", contract.TypeGauge, "count", txDropped)
		netTotal.Set("network_rx_packets", contract.TypeGauge, "count", rxPackets)
		netTotal.Set("network_tx_packets", contract.TypeGauge, "count", txPackets)
		batch.MergeObservation(netTotal)
	}
	batch.AddDiscovery("container_interface", interfaceRows)
	return nil
}

func (c *Collector) collectPods(ctx context.Context, batch *contract.Batch) error {
	var items []map[string]any
	if err := c.client.GetJSON(ctx, "/pods/json", &items); err != nil {
		return err
	}
	include, err := compileInclude(c.cfg.Filters.PodNameInclude)
	if err != nil {
		return err
	}
	exclude, err := compileExclude(c.cfg.Filters.PodNameExclude)
	if err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, item := range items {
		id := asString(item["Id"])
		name := asString(item["Name"])
		if id == "" || !include.MatchString(name) || (exclude != nil && exclude.MatchString(name)) {
			continue
		}
		obs := contract.NewObservation("pod", id, name)
		obs.Status = asString(item["Status"])
		obs.SetLabel("namespace", asString(item["Namespace"]))
		setString(&obs, "namespace", item["Namespace"])
		setFloat(&obs, "created_timestamp", "seconds", asFloat(item["Created"]))
		setFloat(&obs, "infra_containers", "count", boolToInt(asString(item["InfraId"]) != ""))
		containers := asArray(item["Containers"])
		var restarts float64
		for _, raw := range containers {
			restarts += asFloat(asMap(raw)["RestartCount"])
		}
		setFloat(&obs, "containers_total", "count", float64(len(containers)))
		setFloat(&obs, "restarts_total", "count", restarts)
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"id": id, "name": name, "namespace": asString(item["Namespace"])})
	}
	batch.AddDiscovery("pod", rows)
	return nil
}

func (c *Collector) collectImages(ctx context.Context, batch *contract.Batch) error {
	var items []map[string]any
	if err := c.client.GetCachedJSON(ctx, "/images/json", &items); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, item := range items {
		id := asString(item["Id"])
		tag := firstString(item["RepoTags"], "")
		if id == "" {
			continue
		}
		obs := contract.NewObservation("image", id, tag)
		setFloat(&obs, "size_bytes", "bytes", asFloat(item["Size"]))
		setFloat(&obs, "created_timestamp", "seconds", asFloat(item["Created"]))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"id": id, "tag": tag})
	}
	batch.AddDiscovery("image", rows)
	return nil
}

func (c *Collector) collectVolumes(ctx context.Context, batch *contract.Batch) error {
	var items []map[string]any
	if err := c.client.GetCachedJSON(ctx, "/volumes/json", &items); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, item := range items {
		name := asString(item["Name"])
		if name == "" {
			continue
		}
		obs := contract.NewObservation("volume", name, name)
		setString(&obs, "driver", item["Driver"])
		setString(&obs, "scope", item["Scope"])
		obs.Status = "present"
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"name": name, "driver": asString(item["Driver"])})
	}
	batch.AddDiscovery("volume", rows)
	return nil
}

func (c *Collector) collectNetworks(ctx context.Context, batch *contract.Batch) error {
	var items []map[string]any
	if err := c.client.GetCachedJSON(ctx, "/networks/json", &items); err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, item := range items {
		id := asString(item["Id"])
		name := asString(item["Name"])
		if id == "" {
			continue
		}
		obs := contract.NewObservation("network", id, name)
		setBool(&obs, "internal", "boolean", asBool(item["Internal"]))
		setFloat(&obs, "containers_total", "count", float64(len(asMap(item["Containers"]))))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"id": id, "name": name})
	}
	batch.AddDiscovery("network", rows)
	return nil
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

func stateCode(state string) float64 {
	switch strings.ToLower(state) {
	case "running":
		return 1
	case "exited", "stopped":
		return 2
	case "paused":
		return 3
	case "created":
		return 4
	case "dead":
		return 5
	default:
		return 0
	}
}

func healthCode(status string) float64 {
	switch strings.ToLower(status) {
	case "healthy":
		return 1
	case "unhealthy":
		return 2
	case "none", "":
		return 3
	default:
		return 0
	}
}

func errorText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func boolToInt(v bool) float64 {
	if v {
		return 1
	}
	return 0
}

func setString(obs *contract.Observation, name string, value any) {
	if text := asString(value); text != "" {
		obs.Set(name, contract.TypeInfo, "string", text)
	}
}

func setFloat(obs *contract.Observation, name, unit string, value float64) {
	obs.Set(name, contract.TypeGauge, unit, value)
}

func setBool(obs *contract.Observation, name, unit string, value bool) {
	obs.Set(name, contract.TypeGauge, unit, boolToInt(value))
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
	case bool:
		return strconv.FormatBool(v)
	default:
		return ""
	}
}

func firstString(value any, fallback string) string {
	for _, item := range asArray(value) {
		if text := asString(item); text != "" {
			return text
		}
	}
	return fallback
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
		if parsed, err := strconv.ParseFloat(v, 64); err == nil {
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
	case string:
		parsed, err := strconv.ParseBool(v)
		return err == nil && parsed
	}
	return false
}
