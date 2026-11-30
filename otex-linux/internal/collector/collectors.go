package collector

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/rsdenck/otex/otex-linux/internal/contract"
)

func (c *Collector) collectOS(batch *contract.Batch) error {
	host := findObservation(batch, "host", "host")
	data, err := readFile(c.etcRoot, "os-release")
	if err != nil {
		return err
	}
	release := parseKeyValues(string(data))
	for name, key := range map[string]string{
		"os_id": "ID", "os_id_like": "ID_LIKE", "os_pretty_name": "PRETTY_NAME",
		"os_name": "NAME", "os_version_id": "VERSION_ID", "os_version_codename": "VERSION_CODENAME",
		"os_home_url": "HOME_URL", "os_documentation_url": "DOCUMENTATION_URL",
	} {
		setString(host, name, release[key])
	}
	if redhat, err := readLine(c.etcRoot, "redhat-release"); err == nil {
		setString(host, "os_redhat_release", redhat)
	}
	if kernel, err := readLine(c.procRoot, "sys", "kernel", "osrelease"); err == nil {
		setString(host, "kernel_version", kernel)
	}
	if init, err := readLine(c.procRoot, "1", "comm"); err == nil {
		setString(host, "init_process", init)
	}
	if uptime, err := readLine(c.procRoot, "uptime"); err == nil {
		parts := fields(uptime)
		if len(parts) > 0 {
			setFloat(host, "uptime_seconds", "seconds", parseFloat(parts[0]))
		}
	}
	if stat, err := readFile(c.procRoot, "stat"); err == nil {
		for _, line := range strings.Split(string(stat), "\n") {
			if !strings.HasPrefix(line, "btime ") {
				continue
			}
			setFloat(host, "boot_time_seconds", "seconds", parseFloat(strings.TrimPrefix(line, "btime ")))
			break
		}
	}
	return nil
}

func (c *Collector) collectCPU(batch *contract.Batch) error {
	data, err := readFile(c.procRoot, "stat")
	if err != nil {
		return err
	}
	var cpuLine string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "cpu ") {
			cpuLine = line
			break
		}
	}
	if cpuLine == "" {
		return os.ErrInvalid
	}
	values := fields(cpuLine)[1:]
	names := []string{"user", "nice", "system", "idle", "iowait", "irq", "softirq", "steal", "guest", "guest_nice"}
	host := findObservation(batch, "host", "host")
	var total, idle float64
	for index, name := range names {
		if index >= len(values) {
			break
		}
		value := parseFloat(values[index])
		setCounter(host, "cpu_"+name+"_jiffies", "jiffies", value)
		total += value
		if name == "idle" || name == "iowait" {
			idle += value
		}
	}
	setCounter(host, "cpu_total_jiffies", "jiffies", total)
	if c.prevCPU.total > 0 && total > c.prevCPU.total {
		deltaTotal := total - c.prevCPU.total
		deltaIdle := idle - c.prevCPU.idle
		setFloat(host, "cpu_busy_percent", "percent", (deltaTotal-deltaIdle)/deltaTotal*100)
		setFloat(host, "cpu_idle_percent", "percent", deltaIdle/deltaTotal*100)
	}
	c.prevCPU = cpuSnapshot{total: total, idle: idle}
	return nil
}

func (c *Collector) collectMemory(batch *contract.Batch) error {
	data, err := readFile(c.procRoot, "meminfo")
	if err != nil {
		return err
	}
	memKeys := map[string]string{
		"MemTotal": "mem_total", "MemFree": "mem_free", "MemAvailable": "mem_available",
		"Buffers": "buffers", "Cached": "cached", "SwapTotal": "swap_total",
		"SwapFree": "swap_free", "SReclaimable": "sreclaimable", "Shmem": "shmem",
		"Dirty": "dirty", "Writeback": "writeback",
	}
	values := map[string]float64{}
	for _, line := range strings.Split(string(data), "\n") {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		key, ok := memKeys[strings.TrimSpace(parts[0])]
		if !ok {
			continue
		}
		numbers := fields(parts[1])
		if len(numbers) == 0 {
			continue
		}
		values[key] = parseFloat(numbers[0]) * 1024
	}
	host := findObservation(batch, "host", "host")
	for name, value := range values {
		setFloat(host, "memory_"+name+"_bytes", "bytes", value)
	}
	total := values["mem_total"]
	available := values["mem_available"]
	if available == 0 {
		available = values["mem_free"] + values["buffers"] + values["cached"]
	}
	if total > 0 {
		used := total - available
		setFloat(host, "memory_used_bytes", "bytes", used)
		setFloat(host, "memory_available_percent", "percent", available/total*100)
		if available/total < 0.1 {
			record := contract.NewLogRecord("host", "host", "WARN", 13, "available memory is below 10 percent")
			batch.AddLog(record)
		}
	}
	swapTotal, swapFree := values["swap_total"], values["swap_free"]
	if swapTotal > 0 {
		setFloat(host, "swap_used_bytes", "bytes", swapTotal-swapFree)
		setFloat(host, "swap_used_percent", "percent", (swapTotal-swapFree)/swapTotal*100)
	}
	return nil
}

func (c *Collector) collectLoad(batch *contract.Batch) error {
	line, err := readLine(c.procRoot, "loadavg")
	if err != nil {
		return err
	}
	parts := fields(line)
	if len(parts) < 5 {
		return os.ErrInvalid
	}
	host := findObservation(batch, "host", "host")
	for index, name := range []string{"load_average_1m", "load_average_5m", "load_average_15m"} {
		setFloat(host, name, "load", parseFloat(parts[index]))
	}
	runnable := strings.Split(parts[3], "/")
	if len(runnable) == 2 {
		setFloat(host, "runnable_threads", "count", parseFloat(runnable[0]))
		setFloat(host, "total_threads", "count", parseFloat(runnable[1]))
	}
	setCounter(host, "last_pid", "count", parseFloat(parts[4]))
	return nil
}

type processSample struct {
	pid       string
	comm      string
	state     string
	uid       string
	ppid      float64
	rss       float64
	vsize     float64
	cpuTicks  float64
	threads   float64
	nice      float64
	startTime float64
	stateCode float64
}

func (c *Collector) collectProcesses(batch *contract.Batch) error {
	root := filepath.Join(c.procRoot)
	entries, err := os.ReadDir(root)
	if err != nil {
		return err
	}
	samples := make([]processSample, 0)
	for _, entry := range entries {
		if !entry.IsDir() || !isNumeric(entry.Name()) {
			continue
		}
		stat, err := readFile(c.procRoot, entry.Name(), "stat")
		if err != nil {
			continue
		}
		sample, ok := parseProcessStat(string(stat))
		if !ok {
			continue
		}
		if status, err := readFile(c.procRoot, entry.Name(), "status"); err == nil {
			for _, line := range strings.Split(string(status), "\n") {
				if strings.HasPrefix(line, "Uid:") {
					uids := fields(strings.TrimPrefix(line, "Uid:"))
					if len(uids) > 0 {
						sample.uid = uids[0]
					}
					break
				}
			}
		}
		samples = append(samples, sample)
	}
	sort.Slice(samples, func(i, j int) bool { return samples[i].rss > samples[j].rss })
	if len(samples) > c.cfg.Limits.Processes {
		samples = samples[:c.cfg.Limits.Processes]
	}
	rows := make([]map[string]string, 0, len(samples))
	for _, sample := range samples {
		obs := contract.NewObservation("process", sample.pid, sample.comm)
		obs.SetLabel("state", sample.state)
		obs.SetLabel("uid", sample.uid)
		setFloat(&obs, "state_code", "enum", sample.stateCode)
		setFloat(&obs, "parent_pid", "count", sample.ppid)
		setFloat(&obs, "rss_bytes", "bytes", sample.rss*4096)
		setFloat(&obs, "virtual_memory_bytes", "bytes", sample.vsize)
		setCounter(&obs, "cpu_ticks", "ticks", sample.cpuTicks)
		setFloat(&obs, "threads", "count", sample.threads)
		setFloat(&obs, "nice", "count", sample.nice)
		setFloat(&obs, "start_time_ticks", "ticks", sample.startTime)
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"pid": sample.pid, "comm": sanitizeSegment(sample.comm), "state": sample.state})
	}
	host := findObservation(batch, "host", "host")
	setFloat(host, "processes_total", "count", float64(len(entries)))
	batch.AddDiscovery("process", rows)
	return nil
}

func parseProcessStat(content string) (processSample, bool) {
	close := strings.LastIndex(content, ")")
	if close < 0 {
		return processSample{}, false
	}
	pidText := strings.TrimSpace(content[:strings.Index(content, "(")])
	comm := strings.TrimSpace(content[strings.Index(content, "(")+1 : close])
	parts := fields(content[close+1:])
	if len(parts) < 22 {
		return processSample{}, false
	}
	return processSample{
		pid: pidText, comm: comm, state: parts[0], ppid: parseFloat(parts[1]),
		cpuTicks: parseFloat(parts[11]) + parseFloat(parts[12]),
		nice:     parseFloat(parts[16]), threads: parseFloat(parts[17]),
		startTime: parseFloat(parts[19]), vsize: parseFloat(parts[20]), rss: parseFloat(parts[21]),
		stateCode: processStateCode(parts[0]),
	}, true
}

func processStateCode(state string) float64 {
	switch state {
	case "R":
		return 1
	case "S":
		return 2
	case "D":
		return 3
	case "Z":
		return 4
	case "T", "t":
		return 5
	case "I":
		return 6
	default:
		return 0
	}
}

func isNumeric(value string) bool {
	_, err := strconv.ParseUint(value, 10, 64)
	return err == nil
}

func (c *Collector) collectNetwork(batch *contract.Batch) error {
	data, err := readFile(c.procRoot, "net", "dev")
	if err != nil {
		return err
	}
	lines := strings.Split(string(data), "\n")
	if len(lines) < 2 {
		return os.ErrInvalid
	}
	rows := []map[string]string{}
	var totalRx, totalTx float64
	interfaces := 0
	for _, line := range lines[2:] {
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}
		name := strings.TrimSpace(parts[0])
		values := fields(parts[1])
		if name == "" || len(values) < 16 {
			continue
		}
		if interfaces >= c.cfg.Limits.Interfaces {
			break
		}
		interfaces++
		obs := contract.NewObservation("interface", name, name)
		rxBytes, txBytes := parseFloat(values[0]), parseFloat(values[8])
		totalRx += rxBytes
		totalTx += txBytes
		setCounter(&obs, "rx_bytes", "bytes", rxBytes)
		setCounter(&obs, "rx_packets", "count", parseFloat(values[1]))
		setCounter(&obs, "rx_errors", "count", parseFloat(values[2]))
		setCounter(&obs, "rx_dropped", "count", parseFloat(values[3]))
		setCounter(&obs, "tx_bytes", "bytes", txBytes)
		setCounter(&obs, "tx_packets", "count", parseFloat(values[9]))
		setCounter(&obs, "tx_errors", "count", parseFloat(values[10]))
		setCounter(&obs, "tx_dropped", "count", parseFloat(values[11]))
		for metric, filename := range map[string]string{
			"rx_compressed": "rx_compressed", "rx_frame_errors": "rx_frame_errors",
			"tx_compressed": "tx_compressed", "tx_carrier_errors": "tx_carrier_errors",
			"collisions": "collisions",
		} {
			if value, err := readLine(c.sysRoot, "class", "net", name, "statistics", filename); err == nil {
				setCounter(&obs, metric, "count", parseFloat(value))
			}
		}
		if operstate, err := readLine(c.sysRoot, "class", "net", name, "operstate"); err == nil {
			setString(&obs, "operstate", operstate)
		}
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"name": name})
	}
	host := findObservation(batch, "host", "host")
	setCounter(host, "network_rx_bytes", "bytes", totalRx)
	setCounter(host, "network_tx_bytes", "bytes", totalTx)
	batch.AddDiscovery("interface", rows)
	return nil
}

func (c *Collector) collectBlock(batch *contract.Batch) error {
	data, err := readFile(c.procRoot, "diskstats")
	if err != nil {
		return err
	}
	rows := []map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		parts := fields(line)
		if len(parts) < 14 {
			continue
		}
		name := parts[2]
		obs := contract.NewObservation("block_device", name, name)
		setCounter(&obs, "reads", "count", parseFloat(parts[3]))
		setCounter(&obs, "reads_merged", "count", parseFloat(parts[4]))
		setCounter(&obs, "sectors_read", "sectors", parseFloat(parts[5]))
		setCounter(&obs, "read_time_ms", "milliseconds", parseFloat(parts[6]))
		setCounter(&obs, "writes", "count", parseFloat(parts[7]))
		setCounter(&obs, "writes_merged", "count", parseFloat(parts[8]))
		setCounter(&obs, "sectors_written", "sectors", parseFloat(parts[9]))
		setCounter(&obs, "write_time_ms", "milliseconds", parseFloat(parts[10]))
		setFloat(&obs, "in_flight", "count", parseFloat(parts[11]))
		setCounter(&obs, "io_time_ms", "milliseconds", parseFloat(parts[12]))
		setCounter(&obs, "weighted_io_time_ms", "milliseconds", parseFloat(parts[13]))
		if len(parts) > 17 {
			setCounter(&obs, "discards", "count", parseFloat(parts[15]))
			setCounter(&obs, "discard_sectors", "sectors", parseFloat(parts[16]))
			setCounter(&obs, "discard_time_ms", "milliseconds", parseFloat(parts[17]))
		}
		if rotational, err := readLine(c.sysRoot, "block", name, "queue", "rotational"); err == nil {
			setBool(&obs, "rotational", "boolean", parseFloat(rotational) != 0)
		}
		if model, err := readLine(c.sysRoot, "block", name, "device", "model"); err == nil {
			setString(&obs, "model", model)
		}
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"name": name})
	}
	batch.AddDiscovery("block_device", rows)
	return nil
}

func (c *Collector) collectFilesystems(batch *contract.Batch) error {
	data, err := readFile(c.procRoot, "mounts")
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	rows := []map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		parts := fields(line)
		if len(parts) < 3 || seen[parts[1]] {
			continue
		}
		if len(rows) >= c.cfg.Limits.Mounts {
			break
		}
		mountpoint := parts[1]
		seen[mountpoint] = true
		var stats syscall.Statfs_t
		if err := syscall.Statfs(filepath.Clean(mountpoint), &stats); err != nil {
			continue
		}
		blockSize := uint64(stats.Bsize)
		total := float64(stats.Blocks * blockSize)
		free := float64(stats.Bfree * blockSize)
		available := float64(stats.Bavail * blockSize)
		obs := contract.NewObservation("filesystem", mountpoint, mountpoint)
		obs.SetLabel("fstype", parts[2])
		setString(&obs, "source", parts[0])
		setFloat(&obs, "total_bytes", "bytes", total)
		setFloat(&obs, "free_bytes", "bytes", free)
		setFloat(&obs, "available_bytes", "bytes", available)
		if total > 0 {
			usedPercent := (total - available) / total * 100
			setFloat(&obs, "used_percent", "percent", usedPercent)
			if usedPercent > 90 {
				record := contract.NewLogRecord("filesystem", mountpoint, "WARN", 13, "filesystem usage is above 90 percent")
				batch.AddLog(record)
			}
		}
		setFloat(&obs, "inodes_total", "count", float64(stats.Files))
		setFloat(&obs, "inodes_free", "count", float64(stats.Ffree))
		batch.MergeObservation(obs)
		rows = append(rows, map[string]string{"mountpoint": sanitizeSegment(mountpoint), "fstype": sanitizeSegment(parts[2])})
	}
	batch.AddDiscovery("filesystem", rows)
	return nil
}

func (c *Collector) collectCgroup(batch *contract.Batch) error {
	base := filepath.Join(c.sysRoot, "fs", "cgroup")
	obs := contract.NewObservation("cgroup", "root", "root")
	if content, err := readFile(base, "cpu.stat"); err == nil {
		for key, value := range parsePairedKV(string(content)) {
			switch key {
			case "usage_usec":
				setCounter(&obs, "cpu_usage_microseconds", "microseconds", value)
			case "user_usec":
				setCounter(&obs, "cpu_user_microseconds", "microseconds", value)
			case "system_usec":
				setCounter(&obs, "cpu_system_microseconds", "microseconds", value)
			case "nr_periods":
				setCounter(&obs, "cpu_periods", "count", value)
			case "nr_throttled":
				setCounter(&obs, "cpu_throttled", "count", value)
			case "throttled_usec":
				setCounter(&obs, "cpu_throttled_microseconds", "microseconds", value)
			}
		}
	}
	if line, err := readLine(base, "cpu.max"); err == nil {
		parts := fields(line)
		if len(parts) >= 2 {
			if parts[0] != "max" {
				setFloat(&obs, "cpu_quota_microseconds", "microseconds", parseFloat(parts[0]))
			}
			setFloat(&obs, "cpu_period_microseconds", "microseconds", parseFloat(parts[1]))
		}
	}
	if line, err := readLine(base, "memory.current"); err == nil {
		setFloat(&obs, "memory_current_bytes", "bytes", parseFloat(line))
	}
	if line, err := readLine(base, "memory.max"); err == nil && line != "max" {
		limit := parseFloat(line)
		setFloat(&obs, "memory_max_bytes", "bytes", limit)
		if current, err := readLine(base, "memory.current"); err == nil && limit > 0 {
			usage := parseFloat(current) / limit * 100
			setFloat(&obs, "memory_usage_percent", "percent", usage)
			if usage > 90 {
				record := contract.NewLogRecord("cgroup", "root", "WARN", 13, "cgroup memory usage is above 90 percent")
				batch.AddLog(record)
			}
		}
	}
	if line, err := readLine(base, "pids.current"); err == nil {
		setFloat(&obs, "pids_current", "count", parseFloat(line))
	}
	if line, err := readLine(base, "pids.max"); err == nil && line != "max" {
		setFloat(&obs, "pids_max", "count", parseFloat(line))
	}
	ioRows := []map[string]string{}
	if content, err := readFile(base, "io.stat"); err == nil {
		for _, line := range strings.Split(string(content), "\n") {
			parts := fields(line)
			if len(parts) < 2 {
				continue
			}
			device := parts[0]
			deviceObs := contract.NewObservation("cgroup_io_device", device, device)
			for key, value := range parseSpaceKV(strings.Join(parts[1:], " ")) {
				switch key {
				case "rbytes":
					setCounter(&deviceObs, "read_bytes", "bytes", value)
				case "wbytes":
					setCounter(&deviceObs, "write_bytes", "bytes", value)
				case "rios":
					setCounter(&deviceObs, "read_ops", "count", value)
				case "wios":
					setCounter(&deviceObs, "write_ops", "count", value)
				}
			}
			batch.MergeObservation(deviceObs)
			ioRows = append(ioRows, map[string]string{"device": sanitizeSegment(device)})
		}
	}
	batch.MergeObservation(obs)
	batch.AddDiscovery("cgroup_io_device", ioRows)
	return nil
}

func (c *Collector) collectSystemd(batch *contract.Batch) error {
	host := findObservation(batch, "host", "host")
	running := false
	if info, err := os.Stat(filepath.Join(c.runRoot, "system", "system")); err == nil && info.IsDir() {
		running = true
	}
	if init, err := readLine(c.procRoot, "1", "comm"); err == nil && init == "systemd" {
		running = true
	}
	setBool(host, "systemd_running", "boolean", running)
	counts := map[string]float64{}
	rows := []map[string]string{}
	for _, dir := range []string{filepath.Join(c.etcRoot, "systemd", "system"), filepath.Join(c.runRoot, "system", "system")} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			ext := strings.TrimPrefix(filepath.Ext(entry.Name()), ".")
			if ext == "" {
				continue
			}
			counts[ext]++
			if len(rows) < c.cfg.Limits.Mounts {
				rows = append(rows, map[string]string{"unit": sanitizeSegment(entry.Name()), "type": sanitizeSegment(ext)})
			}
		}
	}
	var total float64
	for unitType, count := range counts {
		total += count
		setFloat(host, "systemd_units_"+unitType, "count", count)
	}
	setFloat(host, "systemd_units_total", "count", total)
	batch.AddDiscovery("systemd_unit", rows)
	return nil
}

func (c *Collector) collectSecurity(batch *contract.Batch) error {
	host := findObservation(batch, "host", "host")
	for _, pair := range []struct {
		name  string
		parts []string
	}{
		{"dmi_product_name", []string{"class", "dmi", "id", "product_name"}},
		{"dmi_sys_vendor", []string{"class", "dmi", "id", "sys_vendor"}},
		{"dmi_bios_version", []string{"class", "dmi", "id", "bios_version"}},
		{"dmi_product_uuid", []string{"class", "dmi", "id", "product_uuid"}},
	} {
		if value, err := readLine(c.sysRoot, pair.parts...); err == nil {
			setString(host, pair.name, value)
		}
	}
	if value, err := readLine(c.sysRoot, "fs", "selinux", "enforce"); err == nil {
		setFloat(host, "selinux_enforcing", "boolean", parseFloat(value))
	}
	return nil
}

func (c *Collector) collectEntropy(batch *contract.Batch) error {
	host := findObservation(batch, "host", "host")
	line, err := readLine(c.procRoot, "sys", "kernel", "random", "entropy_avail")
	if err != nil {
		return err
	}
	setFloat(host, "entropy_available_bits", "bits", parseFloat(line))
	if pool, err := readLine(c.procRoot, "sys", "kernel", "random", "poolsize"); err == nil {
		setFloat(host, "entropy_pool_bits", "bits", parseFloat(pool))
	}
	return nil
}

func (c *Collector) collectFileDescriptors(batch *contract.Batch) error {
	line, err := readLine(c.procRoot, "sys", "fs", "file-nr")
	if err != nil {
		return err
	}
	parts := fields(line)
	if len(parts) < 3 {
		return os.ErrInvalid
	}
	host := findObservation(batch, "host", "host")
	allocated, max := parseFloat(parts[0]), parseFloat(parts[2])
	setFloat(host, "fd_allocated", "count", allocated)
	setFloat(host, "fd_max", "count", max)
	if max > 0 {
		setFloat(host, "fd_used_percent", "percent", allocated/max*100)
	}
	return nil
}

func readOptionalLine(root string, parts ...string) string {
	value, err := readLine(root, parts...)
	if err != nil {
		return ""
	}
	return value
}

func parsePairedKV(content string) map[string]float64 {
	out := map[string]float64{}
	values := fields(content)
	for i := 0; i+1 < len(values); i += 2 {
		out[values[i]] = parseFloat(values[i+1])
	}
	return out
}

func parseSpaceKV(content string) map[string]float64 {
	out := map[string]float64{}
	for _, pair := range fields(content) {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			out[parts[0]] = parseFloat(parts[1])
		}
	}
	return out
}
