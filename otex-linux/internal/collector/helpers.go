package collector

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/rsdenck/otex/otex-linux/internal/contract"
)

func procPath(root string, parts ...string) string {
	return filepath.Join(append([]string{root}, parts...)...)
}

func readFile(root string, parts ...string) ([]byte, error) {
	return os.ReadFile(procPath(root, parts...))
}

func readLine(root string, parts ...string) (string, error) {
	data, err := readFile(root, parts...)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(data)), nil
}

func parseFloat(value string) float64 {
	parsed, err := strconv.ParseFloat(strings.TrimSpace(value), 64)
	if err != nil {
		return 0
	}
	return parsed
}

func fields(line string) []string { return strings.Fields(line) }

func parseKeyValues(content string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		value := strings.TrimSpace(parts[1])
		if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
			value = value[1 : len(value)-1]
		}
		out[parts[0]] = value
	}
	return out
}

func setString(obs *contract.Observation, name string, value string) {
	if strings.TrimSpace(value) != "" {
		obs.Set(name, contract.TypeInfo, "string", value)
	}
}

func setFloat(obs *contract.Observation, name, unit string, value float64) {
	obs.Set(name, contract.TypeGauge, unit, value)
}

func setCounter(obs *contract.Observation, name, unit string, value float64) {
	obs.Set(name, contract.TypeCounter, unit, value)
}

func setBool(obs *contract.Observation, name, unit string, value bool) {
	if value {
		setFloat(obs, name, unit, 1)
	} else {
		setFloat(obs, name, unit, 0)
	}
}

func sanitizeSegment(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range value {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		default:
			b.WriteByte('_')
		}
	}
	result := strings.Trim(b.String(), "_")
	if result == "" {
		return "unknown"
	}
	return result
}
