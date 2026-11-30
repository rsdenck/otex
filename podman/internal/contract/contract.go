// Package contract defines the stable data contract shared by OTEX collectors
// and ZT templates. It intentionally has no dependency on Zabbix or Podman.
package contract

import (
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	// Source identifies the OTEX module that produced an observation.
	Source = "otex-podman"
	// ContractVersion is the semantic version of this data contract.
	ContractVersion = "podman.inventory.v1.0.0"
)

// MetricType is the semantic type of a metric.
type MetricType string

const (
	TypeGauge   MetricType = "gauge"
	TypeCounter MetricType = "counter"
	TypeInfo    MetricType = "info"
)

// Metric is a primitive measurement. Complex values must be flattened by the
// collector into deterministic primitive metrics.
type Metric struct {
	Name string     `json:"name"`
	Type MetricType `json:"type"`
	Unit string     `json:"unit,omitempty"`
	// Value is restricted to string, bool, int64 or float64.
	Value any `json:"value"`
}

// Observation describes one monitored entity at one point in time.
type Observation struct {
	Entity          string            `json:"entity"`
	ID              string            `json:"id"`
	Name            string            `json:"name,omitempty"`
	Timestamp       int64             `json:"timestamp"`
	TimestampNS     int64             `json:"timestamp_ns"`
	Source          string            `json:"source"`
	ContractVersion string            `json:"contract_version"`
	Status          string            `json:"status,omitempty"`
	Error           string            `json:"error,omitempty"`
	Labels          map[string]string `json:"labels,omitempty"`
	Metrics         map[string]Metric `json:"metrics"`
}

// Discovery carries low-cardinality identifiers consumed by ZT templates.
// Keys are neutral; each exporter maps them to its own native format.
type Discovery struct {
	Name string              `json:"name"`
	Data []map[string]string `json:"data"`
}

// Batch is the unit emitted by collectors and accepted by exporters.
type Batch struct {
	Source          string        `json:"source"`
	ContractVersion string        `json:"contract_version"`
	Timestamp       int64         `json:"timestamp"`
	TimestampNS     int64         `json:"timestamp_ns"`
	Observations    []Observation `json:"observations"`
	Discoveries     []Discovery   `json:"discoveries"`
}

var metricNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// NewBatch creates a batch stamped with the current time.
func NewBatch() Batch {
	now := time.Now().UTC()
	return Batch{
		Source:          Source,
		ContractVersion: ContractVersion,
		Timestamp:       now.Unix(),
		TimestampNS:     now.UnixNano(),
	}
}

// NewObservation creates a valid observation for an entity.
func NewObservation(entity, id, name string) Observation {
	now := time.Now().UTC()
	return Observation{
		Entity:          entity,
		ID:              id,
		Name:            name,
		Timestamp:       now.Unix(),
		TimestampNS:     now.UnixNano(),
		Source:          Source,
		ContractVersion: ContractVersion,
		Labels:          map[string]string{},
		Metrics:         map[string]Metric{},
	}
}

// Set adds or replaces a metric in an observation.
func (o *Observation) Set(name string, typ MetricType, unit string, value any) {
	o.Metrics[name] = Metric{Name: name, Type: typ, Unit: unit, Value: value}
}

// SetLabel adds a low-cardinality label.
func (o *Observation) SetLabel(key, value string) {
	if o.Labels == nil {
		o.Labels = map[string]string{}
	}
	if value != "" {
		o.Labels[key] = value
	}
}

// Validate checks that a batch conforms to the contract. It is intentionally
// strict so that bad data is caught by unit tests before reaching ZT.
func (b Batch) Validate() error {
	if b.Source != Source {
		return fmt.Errorf("source must be %q, got %q", Source, b.Source)
	}
	if b.ContractVersion != ContractVersion {
		return fmt.Errorf("contract_version must be %q, got %q", ContractVersion, b.ContractVersion)
	}
	if b.Timestamp <= 0 || b.TimestampNS <= 0 {
		return fmt.Errorf("batch timestamps must be positive")
	}

	seenObservations := map[string]bool{}
	for i, o := range b.Observations {
		key := o.Entity + "\x00" + o.ID
		if seenObservations[key] {
			return fmt.Errorf("duplicate observation %s/%s", o.Entity, o.ID)
		}
		seenObservations[key] = true
		if o.Entity == "" || o.ID == "" {
			return fmt.Errorf("observation %d: entity and id are required", i)
		}
		if o.Source != Source || o.ContractVersion != ContractVersion {
			return fmt.Errorf("observation %s/%s: invalid source or contract_version", o.Entity, o.ID)
		}
		if o.Timestamp <= 0 || o.TimestampNS <= 0 {
			return fmt.Errorf("observation %s/%s: invalid timestamps", o.Entity, o.ID)
		}
		for name, m := range o.Metrics {
			if !metricNamePattern.MatchString(name) || m.Name != name {
				return fmt.Errorf("observation %s/%s: invalid metric name %q", o.Entity, o.ID, name)
			}
			switch m.Type {
			case TypeGauge, TypeCounter, TypeInfo:
			default:
				return fmt.Errorf("observation %s/%s: metric %s has invalid type %q", o.Entity, o.ID, name, m.Type)
			}
			if err := validateValue(m.Value); err != nil {
				return fmt.Errorf("observation %s/%s: metric %s: %w", o.Entity, o.ID, name, err)
			}
		}
	}

	seenDiscoveries := map[string]bool{}
	for _, d := range b.Discoveries {
		if d.Name == "" {
			return fmt.Errorf("discovery name is required")
		}
		if seenDiscoveries[d.Name] {
			return fmt.Errorf("duplicate discovery %q", d.Name)
		}
		seenDiscoveries[d.Name] = true
		for _, row := range d.Data {
			for k, v := range row {
				if !metricNamePattern.MatchString(k) {
					return fmt.Errorf("discovery %q: invalid key %q", d.Name, k)
				}
				if strings.ContainsAny(v, "\r\n") {
					return fmt.Errorf("discovery %q: key %q contains a newline", d.Name, k)
				}
			}
		}
	}
	return nil
}

func validateValue(v any) error {
	switch value := v.(type) {
	case string, bool, int, int64, float64:
		if f, ok := v.(float64); ok && math.IsNaN(f) {
			return fmt.Errorf("NaN is not allowed")
		}
		return nil
	default:
		return fmt.Errorf("unsupported value type %T", value)
	}
}

// MergeObservation adds an observation, merging metrics when the entity and ID
// are already present. This lets independent collectors contribute to the same
// host observation without duplicating entity keys.
func (b *Batch) MergeObservation(in Observation) {
	for i := range b.Observations {
		existing := &b.Observations[i]
		if existing.Entity != in.Entity || existing.ID != in.ID {
			continue
		}
		if in.Name != "" {
			existing.Name = in.Name
		}
		if in.Status != "" {
			existing.Status = in.Status
		}
		if in.Error != "" {
			existing.Error = in.Error
		}
		for k, v := range in.Labels {
			existing.SetLabel(k, v)
		}
		for k, v := range in.Metrics {
			existing.Metrics[k] = v
		}
		return
	}
	b.Observations = append(b.Observations, in)
}

// AddDiscovery replaces a discovery with the same name so that repeated
// collection cycles do not duplicate rows.
func (b *Batch) AddDiscovery(name string, data []map[string]string) {
	for i := range b.Discoveries {
		if b.Discoveries[i].Name == name {
			b.Discoveries[i].Data = data
			return
		}
	}
	b.Discoveries = append(b.Discoveries, Discovery{Name: name, Data: data})
}

// SortedObservations returns observations in a deterministic order.
func (b Batch) SortedObservations() []Observation {
	out := append([]Observation(nil), b.Observations...)
	sort.Slice(out, func(i, j int) bool {
		if out[i].Entity != out[j].Entity {
			return out[i].Entity < out[j].Entity
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// Float returns a float64 representation of a metric value.
func Float(v any) (float64, bool) {
	switch value := v.(type) {
	case float64:
		return value, true
	case int64:
		return float64(value), true
	case int:
		return float64(value), true
	case bool:
		if value {
			return 1, true
		}
		return 0, true
	case string:
		f, err := strconv.ParseFloat(value, 64)
		return f, err == nil
	default:
		return 0, false
	}
}

// String returns a canonical string representation of a metric value.
func String(v any) string {
	switch value := v.(type) {
	case string:
		return value
	case bool:
		return strconv.FormatBool(value)
	case float64:
		return strconv.FormatFloat(value, 'f', -1, 64)
	case int64:
		return strconv.FormatInt(value, 10)
	case int:
		return strconv.Itoa(value)
	default:
		return fmt.Sprint(value)
	}
}
