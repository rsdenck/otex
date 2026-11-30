package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-proxmox-ve/internal/config"
)

const testToken = "PVEAPIToken=unit@pve!unitid=unitsecret123"

func testConfig(endpoint string) config.Config {
	cfg := config.Default()
	cfg.Endpoint = endpoint
	cfg.Retry = config.RetryConfig{MaxAttempts: 3, InitialBackoff: 1, MaxBackoff: 5}
	cfg.CacheTTL = 0
	return cfg
}

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewResolvesEndpointAndVerifiesTLSByDefault(t *testing.T) {
	api, err := New(testConfig("https://pve.example:8006/"), silentLogger())
	if err != nil {
		t.Fatalf("New(https) error = %v", err)
	}
	defer api.Close()
	if got, want := api.BaseURL(), "https://pve.example:8006/api2/json"; got != want {
		t.Fatalf("BaseURL() = %q, want %q", got, want)
	}
	transport, ok := api.httpClient.Transport.(*http.Transport)
	if !ok || transport.TLSClientConfig == nil {
		t.Fatal("HTTPS endpoint must configure TLS")
	}
	if transport.TLSClientConfig.InsecureSkipVerify {
		t.Fatal("TLS verification must be enabled by default")
	}
	if transport.TLSClientConfig.MinVersion != tls.VersionTLS12 {
		t.Fatalf("unexpected TLS minimum version: %d", transport.TLSClientConfig.MinVersion)
	}

	plain, err := New(testConfig("http://127.0.0.1:8006"), silentLogger())
	if err != nil {
		t.Fatalf("New(http) error = %v", err)
	}
	defer plain.Close()
	if got, want := plain.BaseURL(), "http://127.0.0.1:8006/api2/json"; got != want {
		t.Fatalf("BaseURL() = %q, want %q", got, want)
	}
	if _, err := New(testConfig("ftp://pve"), silentLogger()); err == nil {
		t.Fatal("expected unsupported endpoint error")
	}
}

func TestGetJSONSendsPVEAPITokenAndVersionedPath(t *testing.T) {
	t.Setenv("OTEX_PROXMOX_VE_API_TOKEN", testToken)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if got := r.Header.Get("Authorization"); got != testToken {
			t.Errorf("unexpected Authorization header: %q", got)
		}
		if r.URL.Path != "/api2/json/version" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"data":{"version":"8.2.2"}}`))
	}))
	defer server.Close()

	api, err := New(testConfig(server.URL), silentLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()

	var out map[string]any
	if err := api.GetJSON(context.Background(), "/version", &out); err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}
	data := out["data"].(map[string]any)
	if data["version"] != "8.2.2" || calls.Load() != 1 {
		t.Fatalf("unexpected result/calls: %#v/%d", out, calls.Load())
	}
}

func TestAuthorizationValueAcceptsBareToken(t *testing.T) {
	if got := authorizationValue("unit@pve!unitid=unitsecret123"); got != testToken {
		t.Fatalf("authorizationValue() = %q, want %q", got, testToken)
	}
	if got := authorizationValue(""); got != "" {
		t.Fatalf("empty token produced %q", got)
	}
	secrets := secretsFromToken(testToken)
	joined := strings.Join(secrets, "|")
	for _, part := range []string{"unitsecret123", "unitid", "unit@pve"} {
		if !strings.Contains(joined, part) {
			t.Errorf("secretsFromToken() missing %q: %#v", part, secrets)
		}
	}
}

func TestRedactRemovesCredentialPatterns(t *testing.T) {
	input := "Authorization: Bearer abcdef123456 password=hunter2 token=xyz api_key: key123 PVEAPIToken=unit@pve!id=shh"
	got := Redact(input)
	for _, secret := range []string{"abcdef123456", "hunter2", "xyz", "key123", "unit@pve!id=shh"} {
		if strings.Contains(got, secret) {
			t.Errorf("Redact() kept %q: %s", secret, got)
		}
	}
	if strings.Contains(got, "\x00") {
		t.Errorf("Redact() kept control characters: %q", got)
	}
}

func TestRetriesOnlyRetryableErrors(t *testing.T) {
	t.Run("500 is retried", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if calls.Add(1) < 3 {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
		}))
		defer server.Close()
		api, err := New(testConfig(server.URL), silentLogger())
		if err != nil {
			t.Fatal(err)
		}
		defer api.Close()
		var out map[string]any
		if err := api.GetJSON(context.Background(), "/version", &out); err != nil {
			t.Fatalf("expected success after retry: %v", err)
		}
		if calls.Load() != 3 {
			t.Fatalf("unexpected calls: %d", calls.Load())
		}
	})

	t.Run("404 is not retried", func(t *testing.T) {
		var calls atomic.Int32
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			calls.Add(1)
			w.WriteHeader(http.StatusNotFound)
		}))
		defer server.Close()
		api, err := New(testConfig(server.URL), silentLogger())
		if err != nil {
			t.Fatal(err)
		}
		defer api.Close()
		var out any
		err = api.GetJSON(context.Background(), "/missing", &out)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusNotFound {
			t.Fatalf("unexpected error: %v", err)
		}
		if calls.Load() != 1 {
			t.Fatalf("expected one call, got %d", calls.Load())
		}
	})
}

func TestCachedJSONAvoidsDuplicateRequests(t *testing.T) {
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		_, _ = w.Write([]byte(`{"data":[{"version":"8.2.2"}]}`))
	}))
	defer server.Close()

	cfg := testConfig(server.URL)
	cfg.CacheTTL = time.Second
	api, err := New(cfg, silentLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()
	for i := 0; i < 2; i++ {
		var out struct {
			Data []map[string]string `json:"data"`
		}
		if err := api.GetCachedJSON(context.Background(), "/version", &out); err != nil {
			t.Fatal(err)
		}
		if len(out.Data) != 1 || out.Data[0]["version"] != "8.2.2" {
			t.Fatalf("unexpected cached result: %#v", out)
		}
	}
	if calls.Load() != 1 {
		t.Fatalf("expected one upstream call, got %d", calls.Load())
	}
}

func TestContextCancellationStopsRequest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		time.Sleep(50 * time.Millisecond)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer server.Close()
	api, err := New(testConfig(server.URL), silentLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Millisecond)
	defer cancel()
	if err := api.GetJSON(ctx, "/slow", &map[string]any{}); err == nil {
		t.Fatal("expected context deadline error")
	}
}

func TestTokenNeverAppearsInErrorsOrLogs(t *testing.T) {
	t.Setenv("OTEX_PROXMOX_VE_API_TOKEN", testToken)
	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, nil))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte("failure for " + testToken + " password=hunter2"))
	}))
	defer server.Close()

	cfg := testConfig(server.URL)
	cfg.Retry = config.RetryConfig{MaxAttempts: 2, InitialBackoff: 1, MaxBackoff: 1}
	api, err := New(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()

	var out any
	err = api.GetJSON(context.Background(), "/version", &out)
	if err == nil {
		t.Fatal("expected API error")
	}
	output := err.Error() + "\n" + logs.String()
	for _, secret := range []string{testToken, "unitsecret123", "hunter2"} {
		if strings.Contains(output, secret) {
			t.Fatalf("credential leaked into error or log: %q\n%s", secret, output)
		}
	}
}
