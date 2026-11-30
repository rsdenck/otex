package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rsdenck/otex/otex-springboot/internal/contract"
	"github.com/rsdenck/otex/otex-springboot/internal/config"
)

type Collector struct {
	client *http.Client
	cfg    *config.Config
}

func New(cfg *config.Config) *Collector {
	return &Collector{
		client: &http.Client{Timeout: time.Duration(cfg.TimeoutSeconds) * time.Second},
		cfg:    cfg,
	}
}

func (c *Collector) Coleta(ctx context.Context) (*contract.TelemetryBatch, error) {
	batch := contract.NewBatch()
	endpoints := []string{"/actuator/health", "/actuator/metrics", "/actuator/info", "/actuator/threaddump", "/actuator/env"}

	for _, ep := range endpoints {
		c.collectEndpoint(ctx, batch, ep)
	}
	return batch, nil
}

func (c *Collector) collectEndpoint(ctx context.Context, batch *contract.TelemetryBatch, path string) {
	url := c.cfg.SpringBootURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}
	if c.cfg.SpringBootToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.SpringBootToken)
	} else if c.cfg.SpringBootUser != "" && c.cfg.SpringBootPassword != "" {
		req.SetBasicAuth(c.cfg.SpringBootUser, c.cfg.SpringBootPassword)
	}
	resp, err := c.client.Do(req)
	if err != nil || resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if resp != nil {
			resp.Body.Close()
		}
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	var raw interface{}
	if json.Unmarshal(body, &raw) != nil {
		return
	}
	c.processJSON(batch, path, raw)
}

func (c *Collector) processJSON(batch *contract.TelemetryBatch, path string, data interface{}) {
	ts := time.Now().UTC()
	resource := contract.Resource{ID: "springboot", Type: "api", Labels: map[string]string{"endpoint": path}}
	batch.Resources = append(batch.Resources, resource)

	switch v := data.(type) {
	case map[string]interface{}:
		for key, value := range data.(map[string]interface{}) {
			switch val := value.(type) {
			case float64:
				batch.Metrics = append(batch.Metrics, contract.Metric{Resource: resource, Name: key, Value: val, Type: "gauge", Labels: map[string]string{"endpoint": path}, Timestamp: ts})
			case bool:
				vv := 0.0
				if val {
					vv = 1
				}
				batch.Metrics = append(batch.Metrics, contract.Metric{Resource: resource, Name: key, Value: vv, Type: "gauge", Labels: map[string]string{"endpoint": path}, Timestamp: ts})
			}
		}
	case []interface{}:
		for i, item := range v {
			c.processJSON(batch, path+fmt.Sprintf("[%d]", i), item)
		}
	}
}
