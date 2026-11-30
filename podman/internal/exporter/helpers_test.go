package exporter

import "github.com/otex/otex-podman/internal/contract"

func testBatch() contract.Batch {
	batch := contract.NewBatch()
	host := contract.NewObservation("host", "host", "podman-node")
	host.Set("api_available", contract.TypeGauge, "boolean", 1)
	host.Set("api_error", contract.TypeInfo, "string", "")
	host.SetLabel("context", "podman-node")
	batch.MergeObservation(host)

	first := contract.NewObservation("container", "cid1", "web")
	first.Set("cpu_percent", contract.TypeGauge, "percent", 1.5)
	first.Set("memory_usage_bytes", contract.TypeGauge, "bytes", 1024)
	first.SetLabel("context", "podman-node")
	first.SetLabel("image", "alpine")
	batch.MergeObservation(first)

	second := contract.NewObservation("container", "cid2", "db")
	second.Set("cpu_percent", contract.TypeGauge, "percent", 2.5)
	second.SetLabel("context", "podman-node")
	batch.MergeObservation(second)

	batch.AddDiscovery("container", []map[string]string{{"id": "cid1", "name": "web"}})
	return batch
}
