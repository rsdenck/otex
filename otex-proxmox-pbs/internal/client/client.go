// Package client implements the Proxmox Backup Server API client: endpoint
// resolution, PBS API tokens, TLS, timeouts, context cancellation, retries and
// a small cache. Credential values are never written to logs or errors.
package client

import (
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
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/rsdenck/otex/otex-proxmox-pbs/contract"
	"github.com/rsdenck/otex/otex-proxmox-pbs/internal/config"
)

const maxResponseBytes = 64 << 20

var (
	pbsCredentialPattern = regexp.MustCompile(`[A-Za-z0-9._@-]+@[A-Za-z0-9._-]+![A-Za-z0-9._-]+[=:][A-Za-z0-9._-]+`)
	authHeaderPattern    = regexp.MustCompile(`(?i)(PBSAPIToken|PVEAPIToken|Authorization)\s*[:=]\s*[^"'&\s,]+`)
	secretFieldPattern   = regexp.MustCompile(`(?i)(password|passwd|secret|token|api[_-]?key)(["']?\s*[:=]\s*["']?)([^"'\s,;&]+)`)
)

// Redact removes credential material from arbitrary text before it can reach
// logs, error strings or exported metadata.
func Redact(value string) string {
	out := secretFieldPattern.ReplaceAllString(value, "${1}${2}REDACTED")
	out = authHeaderPattern.ReplaceAllString(out, "${1}=REDACTED")
	return pbsCredentialPattern.ReplaceAllString(out, "CREDENTIAL=REDACTED")
}

// APIError represents a non-2xx response from the PBS API. The body is
// sanitized when the error is created.
type APIError struct {
	StatusCode int
	Method     string
	Path       string
	Body       string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("pbs api %s %s: status %d: %s", e.Method, e.Path, e.StatusCode, truncate(Redact(e.Body), 300))
}

// Retryable reports whether an error is worth retrying. Only transport errors,
// 429 and 5xx responses are retried.
func Retryable(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusTooManyRequests || apiErr.StatusCode >= 500
	}
	return err != nil
}

// Client is a safe, context-aware PBS API client.
type Client struct {
	httpClient *http.Client
	baseURL    *url.URL
	apiRoot    string
	authHeader string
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
	base, transport, err := resolveEndpoint(cfg, logger)
	if err != nil {
		return nil, err
	}
	token, err := cfg.Auth.Token()
	if err != nil {
		return nil, err
	}
	header, err := tokenHeader(token)
	if err != nil {
		return nil, err
	}
	if !strings.HasPrefix(cfg.Endpoint, "https://") {
		logger.Warn("pbs endpoint does not use https; TLS verification is not active", "endpoint", cfg.Endpoint)
	}
	return &Client{
		httpClient: &http.Client{Transport: transport, Timeout: cfg.Timeout},
		baseURL:    base,
		apiRoot:    strings.Trim(cfg.APIRoot, "/"),
		authHeader: header,
		logger:     logger,
		retry:      cfg.Retry,
		cacheTTL:   cfg.CacheTTL,
		cache:      map[string]cacheEntry{},
	}, nil
}

func tokenHeader(token string) (string, error) {
	if token == "" {
		return "", errors.New("PBS API token is required: PBSAPIToken=user@pbs!tokenid:secret")
	}
	value := strings.TrimSpace(token)
	if prefixPos := strings.Index(value, "PBSAPIToken="); prefixPos >= 0 {
		value = strings.TrimSpace(value[prefixPos+len("PBSAPIToken="):])
	}
	bang := strings.Index(value, "!")
	if bang < 1 || bang >= len(value)-1 {
		return "", errors.New("invalid PBS API token format: expected user@pbs!tokenid:secret")
	}
	secretPos := strings.IndexAny(value[bang+1:], "=:")
	if secretPos < 1 || bang+1+secretPos >= len(value)-1 {
		return "", errors.New("invalid PBS API token format: expected user@pbs!tokenid:secret")
	}
	parts := []string{value[:bang+1], value[bang+1 : bang+1+secretPos], value[bang+2+secretPos:]}
	return "PBSAPIToken=" + parts[0] + parts[1] + ":" + parts[2], nil
}

func resolveEndpoint(cfg config.Config, logger *slog.Logger) (*url.URL, http.RoundTripper, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if !strings.HasPrefix(endpoint, "https://") && !strings.HasPrefix(endpoint, "http://") {
		return nil, nil, errors.New("endpoint must use https:// or http://")
	}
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
	if strings.HasPrefix(endpoint, "https://") {
		tlsCfg, err := buildTLSConfig(cfg.TLS)
		if err != nil {
			return nil, nil, err
		}
		if tlsCfg.InsecureSkipVerify {
			logger.Warn("TLS certificate verification disabled by configuration")
		}
		transport.TLSClientConfig = tlsCfg
	}
	base, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil {
		return nil, nil, fmt.Errorf("parse endpoint: %w", err)
	}
	base.RawQuery = ""
	base.Fragment = ""
	root := strings.Trim(cfg.APIRoot, "/")
	if root == "" {
		return nil, nil, errors.New("api_root is required")
	}
	if !strings.HasSuffix(strings.Trim(base.Path, "/"), root) {
		base.Path = strings.TrimRight(base.Path, "/") + "/" + root
	}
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
			return nil, errors.New("read tls.ca_file failed")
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
			return nil, fmt.Errorf("load tls client certificate failed: %w", err)
		}
		tlsCfg.Certificates = []tls.Certificate{cert}
	}
	return tlsCfg, nil
}

// BaseURL returns the normalized API root, useful for diagnostics and tests.
func (c *Client) BaseURL() string { return c.baseURL.String() }

// HasToken reports whether a credential was resolved without exposing it.
func (c *Client) HasToken() bool { return c.authHeader != "" }

// Close releases idle connections.
func (c *Client) Close() error {
	if t, ok := c.httpClient.Transport.(*http.Transport); ok {
		t.CloseIdleConnections()
	}
	return nil
}

// Ping verifies API availability using the version endpoint.
func (c *Client) Ping(ctx context.Context) error {
	var doc map[string]any
	if err := c.GetCachedJSON(ctx, "/version", &doc); err != nil {
		return err
	}
	if value := firstString(doc, "version", "release"); value == "" {
		return errors.New("pbs version response did not contain a version")
	}
	return nil
}

// GetJSON performs a GET request and decodes the JSON body into out. PBS
// wraps responses in a data envelope; unwrapped JSON is also accepted.
func (c *Client) GetJSON(ctx context.Context, path string, out any) error {
	body, err := c.Get(ctx, path)
	if err != nil {
		return err
	}
	return decodeEnvelope(body, out)
}

// GetCachedJSON caches successful responses for slowly changing endpoints.
func (c *Client) GetCachedJSON(ctx context.Context, path string, out any) error {
	if c.cacheTTL <= 0 {
		return c.GetJSON(ctx, path, out)
	}
	key := path
	c.mu.Lock()
	entry, ok := c.cache[key]
	c.mu.Unlock()
	if ok && time.Now().Before(entry.expires) {
		return decodeEnvelope(entry.value, out)
	}
	body, err := c.Get(ctx, path)
	if err != nil {
		return err
	}
	c.mu.Lock()
	c.cache[key] = cacheEntry{value: append([]byte(nil), body...), expires: time.Now().Add(c.cacheTTL)}
	c.mu.Unlock()
	return decodeEnvelope(body, out)
}

func decodeEnvelope(body []byte, out any) error {
	if out == nil {
		return nil
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(body, &envelope); err == nil {
		if data, ok := envelope["data"]; ok {
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("decode data envelope: %w", err)
			}
			return nil
		}
	}
	if err := json.Unmarshal(body, out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}
	return nil
}

// Get performs a GET request with retries, backoff and Retry-After support.
func (c *Client) Get(ctx context.Context, path string) ([]byte, error) {
	target, err := c.requestURL(path)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 1; attempt <= c.retry.MaxAttempts; attempt++ {
		body, err := c.doGet(ctx, target)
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
		c.logger.Warn("pbs api request failed, retrying",
			"attempt", attempt, "max_attempts", c.retry.MaxAttempts,
			"path", Redact(path), "delay_ms", delay.Milliseconds(), "error", Redact(err.Error()))
		retryTimer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			retryTimer.Stop()
			return nil, ctx.Err()
		case <-retryTimer.C:
		}
	}
	return nil, lastErr
}

func (c *Client) requestURL(path string) (*url.URL, error) {
	suffix := strings.TrimLeft(path, "/")
	if c.apiRoot != "" {
		root := c.apiRoot + "/"
		if suffix == c.apiRoot {
			suffix = ""
		} else if strings.HasPrefix(suffix, root) {
			suffix = strings.TrimLeft(strings.TrimPrefix(suffix, c.apiRoot), "/")
		}
	}
	target, err := url.Parse(strings.TrimRight(c.baseURL.String(), "/") + "/" + suffix)
	if err != nil {
		return nil, fmt.Errorf("parse request path: %w", err)
	}
	return target, nil
}

func (c *Client) doGet(ctx context.Context, target *url.URL) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.String(), nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "otex-proxmox-pbs/"+contract.ModuleVersion)
	if c.authHeader != "" {
		req.Header.Set("Authorization", c.authHeader)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request %s: %w", Redact(target.Path), err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", Redact(target.Path), err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, &APIError{StatusCode: resp.StatusCode, Method: http.MethodGet, Path: Redact(target.Path), Body: Redact(string(body))}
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
	seconds, parseErr := strconv.Atoi(strings.TrimSpace(apiErr.Body))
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

func firstString(doc map[string]any, keys ...string) string {
	for _, key := range keys {
		if value, ok := doc[key].(string); ok && value != "" {
			return value
		}
	}
	return ""
}

// NewRequestURL is exported for tests that need the exact request URL.
func (c *Client) NewRequestURL(path string) string {
	target, err := c.requestURL(path)
	if err != nil {
		return ""
	}
	return target.String()
}
