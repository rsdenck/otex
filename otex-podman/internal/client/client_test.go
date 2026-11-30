package client

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-podman/internal/config"
)

func testConfig(endpoint string) config.Config {
	cfg := config.Default()
	cfg.Endpoint = endpoint
	cfg.APIVersion = "v6.0.0"
	cfg.Retry = config.RetryConfig{MaxAttempts: 3, InitialBackoff: 1, MaxBackoff: 5}
	return cfg
}

func silentLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestNewResolvesEndpointAndBaseURL(t *testing.T) {
	tests := []struct {
		endpoint string
		want     string
	}{
		{"unix:///run/podman/podman.sock", "http://podman/v6.0.0/libpod"},
		{"tcp://127.0.0.1:8899", "http://127.0.0.1:8899/v6.0.0/libpod"},
		{"http://podman.example:8899/", "http://podman.example:8899/v6.0.0/libpod"},
	}
	for _, tc := range tests {
		api, err := New(testConfig(tc.endpoint), silentLogger())
		if err != nil {
			t.Fatalf("New(%s): %v", tc.endpoint, err)
		}
		if got := api.BaseURL(); got != tc.want {
			t.Errorf("BaseURL(%s) = %s; want %s", tc.endpoint, got, tc.want)
		}
		_ = api.Close()
	}
	if _, err := New(testConfig("ftp://podman"), silentLogger()); err == nil {
		t.Fatal("expected unsupported endpoint error")
	}
}

func TestGetJSONSendsTokenAndUsesVersionedPath(t *testing.T) {
	t.Setenv("OTEX_PODMAN_TOKEN", "test-token")
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("unexpected authorization header: %q", got)
		}
		if r.URL.Path != "/v6.0.0/libpod/info" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"version":"ok"}`))
	}))
	defer server.Close()

	api, err := New(testConfig(server.URL), silentLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()

	var out map[string]string
	if err := api.GetJSON(context.Background(), "/info", &out); err != nil {
		t.Fatalf("GetJSON failed: %v", err)
	}
	if out["version"] != "ok" || calls.Load() != 1 {
		t.Fatalf("unexpected result/calls: %#v/%d", out, calls.Load())
	}
}

func TestPingAcceptsPlainTextOK(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/_ping") {
			t.Errorf("unexpected ping path: %s", r.URL.Path)
		}
		_, _ = w.Write([]byte("OK"))
	}))
	defer server.Close()

	api, err := New(testConfig(server.URL), silentLogger())
	if err != nil {
		t.Fatal(err)
	}
	defer api.Close()
	if err := api.Ping(context.Background()); err != nil {
		t.Fatalf("Ping failed: %v", err)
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
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer server.Close()
		api, err := New(testConfig(server.URL), silentLogger())
		if err != nil {
			t.Fatal(err)
		}
		defer api.Close()
		var out map[string]bool
		if err := api.GetJSON(context.Background(), "/info", &out); err != nil {
			t.Fatalf("expected success after retry: %v", err)
		}
		if calls.Load() != 3 || !out["ok"] {
			t.Fatalf("unexpected calls/result: %d/%#v", calls.Load(), out)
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
		if err == nil {
			t.Fatal("expected 404 error")
		}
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
		_, _ = w.Write([]byte(`[{"Id":"img1"}]`))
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
		var images []map[string]string
		if err := api.GetCachedJSON(context.Background(), "/images/json", &images); err != nil {
			t.Fatal(err)
		}
		if len(images) != 1 || images[0]["Id"] != "img1" {
			t.Fatalf("unexpected cached result: %#v", images)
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
