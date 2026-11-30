package exporter

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/otex/otex-podman/internal/config"
	"github.com/otex/otex-podman/internal/contract"
)

const zabbixHeader = "ZBXD\x01"

type senderRequest struct {
	Request string       `json:"request"`
	Data    []senderItem `json:"data"`
	Clock   int64        `json:"clock"`
	NS      int64        `json:"ns"`
}

type senderItem struct {
	Host  string `json:"host"`
	Key   string `json:"key"`
	Value string `json:"value"`
	Clock int64  `json:"clock"`
	NS    int64  `json:"ns"`
}

type senderResponse struct {
	Response string `json:"response"`
	Info     string `json:"info,omitempty"`
	Error    string `json:"error,omitempty"`
}

// ZabbixExporter implements the Zabbix sender protocol in pure Go. It does not
// require the zabbix_sender binary or any runtime other than the produced
// static Go binary.
type ZabbixExporter struct {
	cfg     config.ZabbixConfig
	tlsCfg  *tls.Config
	logger  *slog.Logger
	dialer  *net.Dialer
	timeout time.Duration
}

// NewZabbix creates a Zabbix sender exporter.
func NewZabbix(cfg config.ZabbixConfig, logger *slog.Logger) *ZabbixExporter {
	if logger == nil {
		logger = slog.Default()
	}
	ex := &ZabbixExporter{
		cfg:     cfg,
		logger:  logger,
		dialer:  &net.Dialer{Timeout: 10 * time.Second},
		timeout: 15 * time.Second,
	}
	if cfg.TLS {
		ex.tlsCfg = buildZabbixTLS(cfg)
	}
	return ex
}

func buildZabbixTLS(cfg config.ZabbixConfig) *tls.Config {
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: cfg.TLSInsecure, // #nosec G402 -- explicit operator opt-in
	}
	if cfg.TLSCAFile != "" {
		if pem, err := os.ReadFile(filepath.Clean(cfg.TLSCAFile)); err == nil {
			pool, err := x509.SystemCertPool()
			if err != nil || pool == nil {
				pool = x509.NewCertPool()
			}
			if pool.AppendCertsFromPEM(pem) {
				tlsCfg.RootCAs = pool
			}
		}
	}
	return tlsCfg
}

func (e *ZabbixExporter) Name() string { return "zabbix" }

func (e *ZabbixExporter) Start(context.Context) error { return nil }

func (e *ZabbixExporter) Export(ctx context.Context, batch contract.Batch) error {
	items := BuildZabbixItems(batch, e.cfg.Host)
	if len(items) == 0 {
		return nil
	}
	address := normalizeAddress(e.cfg.Server)
	size := e.cfg.BatchSize
	if size < 1 {
		size = 100
	}
	for start := 0; start < len(items); start += size {
		end := start + size
		if end > len(items) {
			end = len(items)
		}
		if err := e.send(ctx, address, senderRequest{
			Request: "sender data",
			Data:    items[start:end],
			Clock:   batch.Timestamp,
			NS:      batch.TimestampNS % 1_000_000_000,
		}); err != nil {
			return err
		}
	}
	e.logger.Debug("zabbix batch sent", "items", len(items))
	return nil
}

// BuildZabbixItems converts a contract batch to Zabbix sender items.
func BuildZabbixItems(batch contract.Batch, defaultHost string) []senderItem {
	items := make([]senderItem, 0)
	for _, obs := range batch.SortedObservations() {
		for _, name := range SortedMetricNames(obs) {
			metric := obs.Metrics[name]
			items = append(items, senderItem{
				Host:  batchHost(batch, obs),
				Key:   ZabbixKey(obs, name),
				Value: contract.String(metric.Value),
				Clock: obs.Timestamp,
				NS:    obs.TimestampNS % 1_000_000_000,
			})
		}
	}
	for _, discovery := range batch.Discoveries {
		payload, _ := json.Marshal(DiscoveryToZabbix(discovery))
		items = append(items, senderItem{
			Host:  defaultHost,
			Key:   ZabbixDiscoveryKey(discovery.Name),
			Value: string(payload),
			Clock: batch.Timestamp,
			NS:    batch.TimestampNS % 1_000_000_000,
		})
	}
	return items
}

func batchHost(batch contract.Batch, obs contract.Observation) string {
	if host := obs.Labels["context"]; host != "" {
		return host
	}
	if obs.Entity == "host" && obs.Name != "" {
		return obs.Name
	}
	if len(batch.Observations) > 0 {
		if host := batch.Observations[0].Name; host != "" {
			return host
		}
	}
	return "podman-host"
}

func (e *ZabbixExporter) send(ctx context.Context, address string, req senderRequest) error {
	payload, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("marshal zabbix request: %w", err)
	}
	frame := make([]byte, 0, len(zabbixHeader)+8+len(payload))
	frame = append(frame, zabbixHeader...)
	length := make([]byte, 8)
	binary.LittleEndian.PutUint64(length, uint64(len(payload)))
	frame = append(frame, length...)
	frame = append(frame, payload...)

	dialCtx, cancel := context.WithTimeout(ctx, e.timeout)
	defer cancel()

	var conn net.Conn
	if e.tlsCfg != nil {
		conn, err = tls.DialWithDialer(e.dialer, "tcp", address, e.tlsCfg)
	} else {
		conn, err = e.dialer.DialContext(dialCtx, "tcp", address)
	}
	if err != nil {
		return fmt.Errorf("connect to zabbix %s: %w", address, err)
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(e.timeout))

	if _, err := conn.Write(frame); err != nil {
		return fmt.Errorf("send zabbix frame: %w", err)
	}
	response, err := readSenderResponse(conn)
	if err != nil {
		return err
	}
	if response.Response != "success" {
		return fmt.Errorf("zabbix sender rejected batch: %s %s", response.Error, response.Info)
	}
	return nil
}

func readSenderResponse(conn net.Conn) (senderResponse, error) {
	header := make([]byte, 13)
	if _, err := io.ReadFull(conn, header); err != nil {
		return senderResponse{}, fmt.Errorf("read zabbix header: %w", err)
	}
	if string(header[:5]) != "ZBXD\x01" {
		return senderResponse{}, fmt.Errorf("unexpected zabbix header %q", string(header[:5]))
	}
	length := binary.LittleEndian.Uint64(header[5:13])
	if length == 0 || length > 32<<20 {
		return senderResponse{}, fmt.Errorf("invalid zabbix response length %d", length)
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(conn, body); err != nil {
		return senderResponse{}, fmt.Errorf("read zabbix response: %w", err)
	}
	var response senderResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return senderResponse{}, fmt.Errorf("decode zabbix response: %w", err)
	}
	return response, nil
}

func normalizeAddress(server string) string {
	server = strings.TrimSpace(server)
	if _, _, err := net.SplitHostPort(server); err == nil {
		return server
	}
	if strings.Count(server, ":") <= 1 {
		return net.JoinHostPort(server, "10051")
	}
	return server
}

func (e *ZabbixExporter) Close() error { return nil }
