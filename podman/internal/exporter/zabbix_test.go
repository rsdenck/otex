package exporter

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"testing"
	"time"

	"github.com/otex/otex-podman/internal/config"
)

type capturedSender struct {
	request senderRequest
	err     error
}

func startFakeZabbix(t *testing.T, response senderResponse) (string, <-chan capturedSender) {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	results := make(chan capturedSender, 1)

	go func() {
		conn, err := listener.Accept()
		if err != nil {
			results <- capturedSender{err: err}
			return
		}
		defer conn.Close()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))

		header := make([]byte, 13)
		if _, err := io.ReadFull(conn, header); err != nil {
			results <- capturedSender{err: err}
			return
		}
		if string(header[:5]) != "ZBXD\x01" {
			results <- capturedSender{err: fmt.Errorf("bad header %q", header[:5])}
			return
		}
		length := binary.LittleEndian.Uint64(header[5:13])
		payload := make([]byte, length)
		if _, err := io.ReadFull(conn, payload); err != nil {
			results <- capturedSender{err: err}
			return
		}
		var req senderRequest
		if err := json.Unmarshal(payload, &req); err != nil {
			results <- capturedSender{err: err}
			return
		}
		results <- capturedSender{request: req}

		responsePayload, _ := json.Marshal(response)
		responseHeader := make([]byte, 13)
		copy(responseHeader, "ZBXD\x01")
		binary.LittleEndian.PutUint64(responseHeader[5:13], uint64(len(responsePayload)))
		_, _ = conn.Write(append(responseHeader, responsePayload...))
	}()
	return listener.Addr().String(), results
}

func TestZabbixExporterSendsSenderProtocol(t *testing.T) {
	address, captured := startFakeZabbix(t, senderResponse{Response: "success", Info: "processed: 5; failed: 0"})
	cfg := config.ZabbixConfig{Enabled: true, Server: address, Host: "podman-node", BatchSize: 100}
	ex := NewZabbix(cfg, exporterLogger())

	if err := ex.Export(context.Background(), testBatch()); err != nil {
		t.Fatalf("Export failed: %v", err)
	}
	result := <-captured
	if result.err != nil {
		t.Fatalf("fake sender failed: %v", result.err)
	}
	if result.request.Request != "sender data" {
		t.Fatalf("unexpected request: %q", result.request.Request)
	}
	if len(result.request.Data) != 6 {
		t.Fatalf("expected 6 items, got %d: %#v", len(result.request.Data), result.request.Data)
	}
	keys := map[string]bool{}
	for _, item := range result.request.Data {
		keys[item.Key] = true
		if item.Host != "podman-node" {
			t.Fatalf("unexpected item host: %s", item.Host)
		}
	}
	for _, want := range []string{
		"podman.container.cpu_percent[cid1]",
		"podman.container.memory_usage_bytes[cid1]",
		"podman.container.cpu_percent[cid2]",
		"podman.host.api_available",
		"podman.host.api_error",
		"podman.container.discovery",
	} {
		if !keys[want] {
			t.Errorf("missing key %s", want)
		}
	}
}

func TestZabbixExporterHandlesRejection(t *testing.T) {
	address, captured := startFakeZabbix(t, senderResponse{Response: "fail", Error: "invalid item key"})
	ex := NewZabbix(config.ZabbixConfig{Server: address, Host: "podman-node"}, exporterLogger())
	if err := ex.Export(context.Background(), testBatch()); err == nil {
		t.Fatal("expected rejection error")
	}
	result := <-captured
	if result.err != nil {
		t.Fatalf("fake sender failed: %v", result.err)
	}
}

func TestNormalizeAddress(t *testing.T) {
	if got := normalizeAddress("zabbix.example"); got != "zabbix.example:10051" {
		t.Fatalf("unexpected address: %s", got)
	}
	if got := normalizeAddress("zabbix.example:10051"); got != "zabbix.example:10051" {
		t.Fatalf("unexpected address: %s", got)
	}
}
