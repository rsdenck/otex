package goglobal

import "time"

type Metric struct {
	Key   string
	Value string
}

type MetricsBatch struct {
	Host    string
	Metrics []Metric
	Time    time.Time
}
