package collector

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/rsdenck/otex/otex-nginx/internal/contract"
	"github.com/rsdenck/otex/otex-nginx/internal/config"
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
	endpoints := []string{"/nginx_status", "/status", "/api"}

	for _, ep := range endpoints {
		c.collectEndpoint(ctx, batch, ep)
	}
	return batch, nil
}

func (c *Collector) collectEndpoint(ctx context.Context, batch *contract.TelemetryBatch, path string) {
	url := c.cfg.NginxURL + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return
	}
	if c.cfg.NginxToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.cfg.NginxToken)
	} else if c.cfg.NginxUser != "" && c.cfg.NginxPassword != "" {
		req.SetBasicAuth(c.cfg.NginxUser, c.cfg.NginxPassword)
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
		batch.Metrics = append(batch.Metrics, contract.Metric{
			Resource: contract.Resource{ID: "nginx", Type: "api", Labels: map[string]string{"endpoint": path}},
			Name:     "response_size",
			Value:    float64(len(body)),
			Type:     "counter",
			Labels:   map[string]string{"endpoint": path},
			Timestamp: time.Now().UTC(),
		})
		return
	}
	c.processJSON(batch, path, raw)
}

func (c *Collector) processJSON(batch *contract.TelemetryBatch, path string, data interface{}) {
	ts := time.Now().UTC()
	resource := contract.Resource{ID: "nginx", Type: "api", Labels: map[string]string{"endpoint": path}}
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
