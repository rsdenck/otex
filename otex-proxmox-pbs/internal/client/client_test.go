package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
)

const fixtureToken = "fixture@pbs!readonly:unit-test-credential"

func fixtureConfig(endpoint string) config.Config {
	cfg := config.Default()
	cfg.Endpoint = endpoint
	cfg.Auth = config.AuthConfig{TokenEnv: "OTEX_PROXMOX_PBS_TEST_TOKEN"}
	cfg.CacheTTL = 0
	return cfg
}

func TestNewValidatesConfig(t *testing.T) {
	cfg := fixtureConfig("https://pbs.example.test")
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)

	if _, err := New(cfg, nil); err != nil {
		t.Fatalf("New: %v", err)
	}
	cfg.Endpoint = "ftp://pbs.example.test"
	if _, err := New(cfg, nil); err == nil {
		t.Fatal("expected invalid endpoint to fail")
	}
	cfg = fixtureConfig("https://pbs.example.test")
	cfg.Auth.TokenEnv = "OTEX_PROXMOX_PBS_TEST_MISSING_TOKEN"
	if _, err := New(cfg, nil); err == nil {
		t.Fatal("expected missing token to fail")
	}
}

func TestRequestURLNormalizesAPIRoot(t *testing.T) {
	cfg := fixtureConfig("https://pbs.example.test/api2/json")
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	api, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if got := api.NewRequestURL("version"); got != "https://pbs.example.test/api2/json/version" {
		t.Errorf("request URL = %q", got)
	}
	if got := api.NewRequestURL("/api2/json/version"); got != "https://pbs.example.test/api2/json/version" {
		t.Errorf("request URL with root = %q", got)
	}
	if !api.HasToken() {
		t.Error("HasToken = false")
	}
}

func TestGetJSONSendsTokenAndUnwrapsEnvelope(t *testing.T) {
	authCh := make(chan string, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authCh <- r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"data":{"version":"8.2.0","release":"8.2"}}`))
	}))
	defer srv.Close()

	cfg := fixtureConfig(srv.URL)
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	api, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var payload struct {
		Version string `json:"version"`
		Release string `json:"release"`
	}
	if err := api.GetJSON(context.Background(), "/version", &payload); err != nil {
		t.Fatalf("GetJSON: %v", err)
	}
	if payload.Version != "8.2.0" || payload.Release != "8.2" {
		t.Errorf("payload = %#v", payload)
	}
	if auth := <-authCh; auth != "PBSAPIToken="+fixtureToken {
		t.Errorf("Authorization = %q", auth)
	}
}

func TestTokenHeaderNormalizesSeparator(t *testing.T) {
	got, err := tokenHeader("user@pbs!readonly=unit-test-credential")
	if err != nil {
		t.Fatalf("tokenHeader: %v", err)
	}
	if got != "PBSAPIToken=user@pbs!readonly:unit-test-credential" {
		t.Errorf("header = %q", got)
	}
	if _, err := tokenHeader("not-a-token"); err == nil {
		t.Error("expected invalid token to fail")
	}
}

func TestRetryAndRedaction(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) < 3 {
			http.Error(w, "temporary failure "+fixtureToken, http.StatusServiceUnavailable)
			return
		}
		_, _ = w.Write([]byte(`{"data":{"ok":true}}`))
	}))
	defer srv.Close()

	var logs bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
	cfg := fixtureConfig(srv.URL)
	cfg.Retry.MaxAttempts = 3
	cfg.Retry.InitialBackoff = 1
	cfg.Retry.MaxBackoff = 2
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	api, err := New(cfg, logger)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var payload struct {
		OK bool `json:"ok"`
	}
	if err := api.GetJSON(context.Background(), "/version", &payload); err != nil {
		t.Fatalf("GetJSON: %v", err)
	}
	if attempts.Load() != 3 {
		t.Errorf("attempts = %d", attempts.Load())
	}
	if !payload.OK {
		t.Error("payload.ok = false")
	}
	if strings.Contains(logs.String(), "unit-test-credential") {
		t.Errorf("token leaked into logs: %s", logs.String())
	}
}

func TestAPIErrorBodyIsRedacted(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"errors":{"token":"` + fixtureToken + `"}}`))
	}))
	defer srv.Close()

	cfg := fixtureConfig(srv.URL)
	cfg.Retry.MaxAttempts = 1
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	api, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = api.GetJSON(context.Background(), "/version", &struct{}{})
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*APIError)
	if !ok {
		t.Fatalf("error type = %T", err)
	}
	for name, value := range map[string]string{
		"error": apiErr.Error(),
		"body":  apiErr.Body,
	} {
		if strings.Contains(value, "unit-test-credential") {
			t.Errorf("token leaked into %s: %s", name, value)
		}
	}
	encoded, err := json.Marshal(apiErr)
	if err != nil {
		t.Fatalf("marshal error: %v", err)
	}
	if strings.Contains(string(encoded), "unit-test-credential") {
		t.Errorf("token leaked into JSON: %s", encoded)
	}
}

func TestRedactRemovesCredentialPatterns(t *testing.T) {
	got := Redact("header PBSAPIToken=" + fixtureToken + " and token=" + fixtureToken)
	for _, secret := range []string{"unit-test-credential", fixtureToken} {
		if strings.Contains(got, secret) {
			t.Errorf("Redact = %q", got)
		}
	}
}

func TestContextCancellationStopsRetry(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "retry", http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	cfg := fixtureConfig(srv.URL)
	cfg.Retry.MaxAttempts = 5
	cfg.Retry.InitialBackoff = 1000
	cfg.Retry.MaxBackoff = 2000
	t.Setenv(cfg.Auth.TokenEnv, fixtureToken)
	api, err := New(cfg, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := api.GetJSON(ctx, "/version", &struct{}{}); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("expected deadline exceeded, got %v", err)
	}
}
