package goglobal

import (
	"bufio"
	"os"
	"strings"
)

// Simple line-based parser for potential future extensibility.
// Each line: key=value or key value
func ParseMetricsFromFile(path string) ([]Metric, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Metric
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// try key=value
		if idx := strings.Index(line, "="); idx > -1 {
			key := strings.TrimSpace(line[:idx])
			val := strings.TrimSpace(line[idx+1:])
			out = append(out, Metric{Key: key, Value: val})
			continue
		}
		// try space separated: key value
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			out = append(out, Metric{Key: parts[0], Value: strings.Join(parts[1:], " ")})
		}
	}
	return out, scanner.Err()
}
