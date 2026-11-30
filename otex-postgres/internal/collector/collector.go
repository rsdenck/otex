package collector

import (
	"context"
	"fmt"
	"time"

	"github.com/rsdenck/otex/otex-postgres/internal/contract"
	"github.com/rsdenck/otex/otex-postgres/internal/config"
)

type Collector struct {
	cfg *config.Config
}

func New(cfg *config.Config) *Collector {
	return &Collector{cfg: cfg}
}

func (c *Collector) Coleta(ctx context.Context) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()
	ts := time.Now().UTC()

	resource := contract.Resource{
		ID:   c.cfg.PostgresHost,
		Type: "postgresql",
		Labels: map[string]string{
			"host": c.cfg.PostgresHost,
			"port": fmt.Sprintf("%d", c.cfg.PostgresPort),
			"db":   c.cfg.PostgresDB,
		},
	}
	batch.Resources = append(batch.Resources, resource)

	// Coleta metricas simuladas (substituir por consulta real ao Postgres quando driver estiver disponível)
	batch.Metrics = append(batch.Metrics, contract.Metric{
		Resource:   resource,
		Name:       "postgres.up",
		Value:      1,
		Type:       "gauge",
		Unit:       "boolean",
		Labels:     map[string]string{"db": c.cfg.PostgresDB},
		Timestamp:  ts,
	})

	return batch, nil
}
