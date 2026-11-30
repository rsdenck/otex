package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rsdenck/otex/otex-traefik/internal/contract"
	"github.com/rsdenck/otex/otex-traefik/internal/config"
)

// Collector coleta telemetria da API do Traefik.
type Collector struct {
	client *http.Client
	cfg    *config.Config
}

// New cria um novo coletor.
func New(cfg *config.Config) *Collector {
	return &Collector{
		client: &http.Client{
			Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second,
		},
		cfg: cfg,
	}
}

// Coleta faz requisicoes a endpoints da API do Traefik e retorna telemetria.
func (c *Collector) Coleta(ctx context.Context) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()

	endpoints := []string{
		"/api/overview",
		"/api/http/routers",
		"/api/http/services",
		"/api/http/middlewares",
		"/api/tcp/routers",
		"/api/tcp/services",
		"/api/udp/routers",
		"/api/entrypoints",
		"/api/ping",
	}

	for _, ep := range endpoints {
		if err := c.collectEndpoint(ctx, batch, ep); err != nil {
			// Erros parciais nao abortam a coleta inteira
			continue
		}
	}

	return batch, nil
}

func (c *Collector) collectEndpoint(ctx context.Context, batch *contract.TelemetryBatch, path string) error {
	url := c.cfg.APIEndpoint() + path

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("criar requisicao %s: %w", path, err)
	}

	if c.cfg.TraefikToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.TraefikToken)
	} else if c.cfg.TraefikUser != "" && c.cfg.TraefikPassword != "" {
		req.SetBasicAuth(c.cfg.TraefikUser, c.cfg.TraefikPassword)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("executar requisicao %s: %w", path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("ler resposta %s: %w", path, err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("status %d para %s", resp.StatusCode, path)
	}

	// Tenta interpretar como JSON generico
	var raw interface{}
	if err := json.Unmarshal(body, &raw); err != nil {
		// Se nao for JSON, registra como log bruto
		batch.Logs = append(batch.Logs, contract.Log{
			Resource: contract.Resource{
				ID:   "traefik",
				Type: "api",
				Labels: map[string]string{
					"endpoint": path,
				},
			},
			Level:      "info",
			Message:    string(body),
			Attributes: map[string]string{"endpoint": path},
			Timestamp:  time.Now().UTC(),
		})
		return nil
	}

	c.processJSON(batch, path, raw)
	return nil
}

func (c *Collector) processJSON(batch *contract.TelemetryBatch, path string, data interface{}) {
	ts := time.Now().UTC()

	switch v := data.(type) {
	case map[string]interface{}:
		c.processMap(batch, path, v, ts)
	case []interface{}:
		for i, item := range v {
			c.processMap(batch, path+fmt.Sprintf("[%d]", i), item, ts)
		}
	}
}

func (c *Collector) processMap(batch *contract.TelemetryBatch, path string, data map[string]interface{}, ts time.Time) {
	resource := contract.Resource{
		ID:   "traefik",
		Type: "api",
		Labels: map[string]string{
			"endpoint": path,
		},
	}

	batch.Resources = append(batch.Resources, resource)

	for key, value := range data {
		switch val := value.(type) {
		case float64:
			batch.Metrics = append(batch.Metrics, contract.Metric{
				Resource: resource,
				Name:     key,
				Value:    val,
				Type:     "gauge",
				Labels:   map[string]string{"endpoint": path},
				Timestamp: ts,
			})
		case string:
			batch.Metrics = append(batch.Metrics, contract.Metric{
				Resource: resource,
				Name:     key,
				Value:    0,
				Type:     "gauge",
				Labels:   map[string]string{"endpoint": path, "value": val},
				Timestamp: ts,
			})
		case bool:
			v := 0.0
			if val {
				v = 1
			}
			batch.Metrics = append(batch.Metrics, contract.Metric{
				Resource: resource,
				Name:     key,
				Value:    v,
				Type:     "gauge",
				Labels:   map[string]string{"endpoint": path},
				Timestamp: ts,
			})
		}
	}
}
