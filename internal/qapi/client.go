// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

// Package qapi is a slim HTTP client for the QuantumAPI control plane.
//
// It is intentionally self-contained (no dependency on the qapi CLI's pkg/api)
// so the Terraform provider can be released as an independent module.
package qapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	defaultEndpoint = "https://api.quantumapi.eu"
	defaultTimeout  = 30 * time.Second
	userAgent       = "terraform-provider-quantumapi"
)

// Client is the QuantumAPI HTTP client used by the Terraform provider.
type Client struct {
	endpoint   string
	apiKey     string
	tenantID   string
	httpClient *http.Client
	userAgent  string
}

// Config carries provider-level configuration into the client.
type Config struct {
	Endpoint string
	APIKey   string
	TenantID string

	// Optional overrides (mainly for tests).
	HTTPClient *http.Client
	UserAgent  string
}

// NewClient constructs a Client from the given Config. It validates required
// fields and applies sensible defaults.
func NewClient(cfg Config) (*Client, error) {
	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	if endpoint == "" {
		endpoint = defaultEndpoint
	}
	if cfg.APIKey == "" {
		return nil, errors.New("qapi: api_key is required")
	}

	httpClient := cfg.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: defaultTimeout}
	}

	ua := cfg.UserAgent
	if ua == "" {
		ua = userAgent
	}

	return &Client{
		endpoint:   endpoint,
		apiKey:     cfg.APIKey,
		tenantID:   cfg.TenantID,
		httpClient: httpClient,
		userAgent:  ua,
	}, nil
}

// Endpoint returns the configured base URL (no trailing slash).
func (c *Client) Endpoint() string { return c.endpoint }

// TenantID returns the optional tenant ID override.
func (c *Client) TenantID() string { return c.tenantID }

// Error is the typed error returned by the client for non-2xx responses.
type Error struct {
	StatusCode int
	Code       string
	Message    string
	Body       string
}

func (e *Error) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("qapi: HTTP %d: %s (%s)", e.StatusCode, e.Message, e.Code)
	}
	return fmt.Sprintf("qapi: HTTP %d: %s", e.StatusCode, e.Message)
}

// IsNotFound reports whether the error is a 404.
func IsNotFound(err error) bool {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		return apiErr.StatusCode == http.StatusNotFound
	}
	return false
}

// Do executes an HTTP request and decodes the JSON response into out (if non-nil).
//
// path may be relative (it will be appended to the configured endpoint) or
// absolute (must start with the configured endpoint or it will be used as-is).
func (c *Client) Do(ctx context.Context, method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("qapi: marshal request: %w", err)
		}
		reader = bytes.NewReader(buf)
	}

	full := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		full = c.endpoint + path
	}

	if _, err := url.Parse(full); err != nil {
		return fmt.Errorf("qapi: invalid URL: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, method, full, reader)
	if err != nil {
		return fmt.Errorf("qapi: build request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("X-Api-Key", c.apiKey)
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-Id", c.tenantID)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("qapi: request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("qapi: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		apiErr := &Error{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
			Body:       string(respBody),
		}
		// Best-effort decode of {"error": "...", "message": "..."} bodies.
		var parsed struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if jsonErr := json.Unmarshal(respBody, &parsed); jsonErr == nil {
			if parsed.Message != "" {
				apiErr.Message = parsed.Message
			}
			if parsed.Error != "" {
				apiErr.Code = parsed.Error
			}
		}
		return apiErr
	}

	if out != nil && len(respBody) > 0 {
		if err := json.Unmarshal(respBody, out); err != nil {
			return fmt.Errorf("qapi: decode response: %w", err)
		}
	}
	return nil
}

// DoRaw is like Do but returns the raw response body as a string. It is
// intended for endpoints that return non-JSON payloads (e.g. PEM-encoded
// certificates served as `application/x-pem-file`).
func (c *Client) DoRaw(ctx context.Context, method, path string, body any) (string, error) {
	var reader io.Reader
	if body != nil {
		buf, err := json.Marshal(body)
		if err != nil {
			return "", fmt.Errorf("qapi: marshal request: %w", err)
		}
		reader = bytes.NewReader(buf)
	}

	full := path
	if !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		full = c.endpoint + path
	}

	req, err := http.NewRequestWithContext(ctx, method, full, reader)
	if err != nil {
		return "", fmt.Errorf("qapi: build request: %w", err)
	}
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "*/*")
	req.Header.Set("X-Api-Key", c.apiKey)
	if c.tenantID != "" {
		req.Header.Set("X-Tenant-Id", c.tenantID)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("qapi: request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("qapi: read response: %w", err)
	}

	if resp.StatusCode >= 400 {
		apiErr := &Error{
			StatusCode: resp.StatusCode,
			Message:    http.StatusText(resp.StatusCode),
			Body:       string(respBody),
		}
		var parsed struct {
			Error   string `json:"error"`
			Message string `json:"message"`
		}
		if jsonErr := json.Unmarshal(respBody, &parsed); jsonErr == nil {
			if parsed.Message != "" {
				apiErr.Message = parsed.Message
			}
			if parsed.Error != "" {
				apiErr.Code = parsed.Error
			}
		}
		return "", apiErr
	}

	return string(respBody), nil
}
