// Package client implements the Podman REST API client: endpoint resolution,
// API tokens, TLS, timeouts, context cancellation, retries and a small cache.
package client

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rsdenck/otex/otex-podman/internal/config"
)

const maxResponseBytes = 64 << 20

// APIError represents a non-2xx response from the Podman API.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("podman api %s %s: status %d: %s", e.Method, e.Path, e.StatusCode, truncate(e.Body, 300))
}

// Retryable reports whether an error is worth retrying.
func Retryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusTooManyRequests || apiErr.StatusCode >= 500
	}
	return err != nil
}

// Client is a safe, context-aware Podman API client.
type Client struct {
	httpClient *http.Client
	baseURL    *url.URL
	token      string
	logger     *slog.Logger
	retry      config.RetryConfig
	cacheTTL   time.Duration

	mu    sync.Mutex
	cache map[string]cacheEntry
}

type cacheEntry struct {
	value   []byte
	expires time.Time
}

// New builds a client from external configuration.
func New(cfg config.Config, logger *slog.Logger) (*Client, error) {
	if logger == nil {
		logger = slog.Default()
	}
	base, transport, err := resolveEndpoint(cfg)
	if err != nil {
		return nil, err
	}
	token, err := cfg.Auth.Token()
	if err != nil {
		return nil, err
	}
	return &Client{
		httpClient: &http.Client{Transport: transport, Timeout: cfg.Timeout},
		baseURL:    base,
		token:      token,
		logger:     logger,
		retry:      cfg.Retry,
		cacheTTL:   cfg.CacheTTL,
		cache:      map[string]cacheEntry{},
	}, nil
}

func resolveEndpoint(cfg config.Config) (*url.URL, http.RoundTripper, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	transport := &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		MaxIdleConns:        20,
		IdleConnTimeout:     30 * time.Second,
		TLSHandshakeTimeout: 5 * time.Second,
	}

	var rawBase string
	switch {
	case strings.HasPrefix(endpoint, "unix://"):
		socket := strings.TrimPrefix(endpoint, "unix://")
		if socket == "" {
			return nil, nil, errors.New("unix endpoint is missing socket path")
		}
		transport.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{Timeout: 5 * time.Second}).DialContext(ctx, "unix", socket)
		}
		rawBase = "http://podman"
	case strings.HasPrefix(endpoint, "tcp://"):
		host := strings.TrimPrefix(endpoint, "tcp://")
		if host == "" {
			return nil, nil, errors.New("tcp endpoint is missing host")
		}
		rawBase = "http://" + host
	case strings.HasPrefix(endpoint, "http://"), strings.HasPrefix(endpoint, "https://"):
		rawBase = endpoint
	default:
		return nil, nil, fmt.Errorf("unsupported endpoint %q: use unix://, tcp://, http:// or https://", endpoint)
	}

	if strings.HasPrefix(rawBase, "https://") {
		tlsCfg, err := buildTLSConfig(cfg.TLS)
		if err != nil {
			return nil, nil, err
		}
		transport.TLSClientConfig = tlsCfg
	}

	base, err := url.Parse(strings.TrimRight(rawBase, "/"))
	if err != nil {
		return nil, nil, fmt.Errorf("parse endpoint: %w", err)
	}
	version := strings.Trim(cfg.APIVersion, "/")
	base.Path = strings.TrimRight(base.Path, "/") + "/" + version + "/libpod"
	return base, transport, nil
}

func buildTLSConfig(cfg config.TLSConfig) (*tls.Config, error) {
	minVersion := uint16(tls.VersionTLS12)
	switch cfg.MinVersion {
	case "", "1.2":
	case "1.3":
		minVersion = tls.VersionTLS13
	default:
		return nil, fmt.Errorf("unsupported tls.min_version %q", cfg.MinVersion)
	}

	tlsCfg := &tls.Config{
		MinVersion:         minVersion,
		InsecureSkipVerify: cfg.InsecureSkipVerify, // #nosec G402 -- explicit operator opt-in
	}
	if cfg.CAFile != "" {
		pem, err := os.ReadFile(filepath.Clean(cfg.CAFile))
		if err != nil {
			return nil, fmt.Errorf("read tls.ca_file: %w", err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("tls.ca_file does not contain a valid PEM certificate")
		}
		tlsCfg.RootCAs = pool
	}
	if cfg.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(filepath.Clean(cfg.CertFile), filepath.Clean(cfg.KeyFile))
		if err != nil {
			return nil, fmt.Errorf("load tls client certificate: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}
	return tlsCfg, nil
}

// BaseURL returns the normalized API root, useful for diagnostics and tests.
func (c *Client) BaseURL() string { return c.baseURL.String() }

// Close releases idle connections.
func (c *Client) Close() error {
	if t, ok := c.httpClient.Transport.(*http.Transport); ok {
		t.CloseIdleConnections()
	}
	return nil
}

// Ping verifies API availability.
func (c *Client) Ping(ctx context.Context) error {
	body, err := c.Get(ctx, "/_ping")
	if err != nil {
		return err
	}
	if !strings.Contains(strings.ToUpper(string(body)), "OK") {
		return fmt.Errorf("unexpected ping response %q", truncate(string(body), 100))
	}
	return nil
}

// GetJSON performs a GET request and decodes the JSON body into out.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	body, err := c.Get(ctx, path)
	if err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	return nil
}

// GetCachedJSON caches successful responses for expensive, slowly-changing
// endpoints such as /system/df and /images/json.
func (c *Client) GetCachedJSON(ctx context.Context, path string, out any) error {
	if c.cacheTTL <= 0 {
		return c.GetJSON(ctx, path, out)
	}
	key := path
	c.mu.Lock()
	entry, ok := c.cache[key]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		if err := json.Unmarshal(entry.value, out); err != nil {
			return fmt.Errorf("decode cached %s: %w", path, err)
		}
		return nil
	}

	body, err := c.Get(ctx, path)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.cache[key] = cacheEntry{value: append([]byte(nil), body...), expires: time.Now().Add(c.cacheTTL)}
	c.mu.Unlock()
	return json.Unmarshal(body, out)
}

// Get performs a GET request with retries, backoff and Retry-After support.
func (c *Client) Get(ctx context.Context, path string) ([]byte, error) {
	parsed, err := url.Parse(path)
	if err != nil {
		return nil, fmt.Errorf("parse request path %s: %w", path, err)
	}
	target := *c.baseURL
	target.Path = strings.TrimRight(target.Path, "/") + "/" + strings.TrimLeft(parsed.Path, "/")
	target.RawQuery = parsed.RawQuery

	var lastErr error
	for attempt := 1; attempt <= c.retry.MaxAttempts; attempt++ {
		body, err := c.doGet(ctx, &target)
		if err == nil {
			return body, nil
		}
		lastErr = err
		if !Retryable(err) || attempt == c.retry.MaxAttempts {
			return nil, err
		}
		delay := c.backoff(attempt)
		if retryAfter, ok := retryAfterSeconds(err); ok && retryAfter > delay {
			delay = retryAfter
		}
		c.logger.Warn("podman api request failed, retrying",
			"attempt", attempt, "max_attempts", c.retry.MaxAttempts,
			"path", path, "delay_ms", delay.Milliseconds(), "error", err.Error())
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func (c *Client) doGet(ctx context.Context, target *url.URL) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "otex-podman/0.3.0")
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", target.Path, err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", target.Path, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Method: http.MethodGet, Path: target.Path, Body: string(body)}
	}
	return body, nil
}

func (c *Client) backoff(attempt int) time.Duration {
	base := time.Duration(c.retry.InitialBackoff) * time.Millisecond
	for i := 1; i < attempt; i++ {
		base *= 2
		if base >= time.Duration(c.retry.MaxBackoff)*time.Millisecond {
			base = time.Duration(c.retry.MaxBackoff) * time.Millisecond
			break
		}
	}
	if base <= 0 {
		return 0
	}
	jitter := time.Duration(rand.Int63n(int64(base/4) + 1)) // #nosec G404 -- jitter does not need crypto strength
	return base + jitter
}

func retryAfterSeconds(err error) (time.Duration, bool) {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests {
		return 0, false
	}
	seconds, parseErr := strconv.Atoi(apiErr.Body)
	if parseErr != nil {
		return 0, false
	}
	return time.Duration(seconds) * time.Second, true
}

func truncate(value string, max int) string {
	value = strings.TrimSpace(value)
	if len(value) <= max {
		return value
	}
	return value[:max] + "..."
}

// NewRequestURL is exported for tests that need the exact request URL.
func (c *Client) NewRequestURL(path string) string {
	parsed, err := url.Parse(path)
	if err != nil {
		return ""
	}
	target := *c.baseURL
	target.Path = strings.TrimRight(target.Path, "/") + "/" + strings.TrimLeft(parsed.Path, "/")
	target.RawQuery = parsed.RawQuery
	return target.String()
}

// DecodeJSON is a small helper used by collectors and tests.
func DecodeJSON(data []byte, out any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	return decoder.Decode(out)
}
