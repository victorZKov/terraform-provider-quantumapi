// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClient_RequiresAPIKey(t *testing.T) {
	t.Parallel()

	_, err := NewClient(Config{Endpoint: "https://example.com"})
	if err == nil {
		t.Fatal("expected error when api_key is empty")
	}
	if !strings.Contains(err.Error(), "api_key is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestNewClient_DefaultsEndpoint(t *testing.T) {
	t.Parallel()

	c, err := NewClient(Config{APIKey: "qapi_sk_x"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Endpoint() != "https://api.quantumapi.eu" {
		t.Fatalf("unexpected default endpoint: %s", c.Endpoint())
	}
}

func TestNewClient_TrimsTrailingSlash(t *testing.T) {
	t.Parallel()

	c, err := NewClient(Config{APIKey: "k", Endpoint: "https://example.com/"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.Endpoint() != "https://example.com" {
		t.Fatalf("expected trailing slash trimmed: %s", c.Endpoint())
	}
}

func TestDo_SetsAuthAndTenantHeaders(t *testing.T) {
	t.Parallel()

	var seen *http.Request
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Clone(r.Context())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":"abc"}`))
	}))
	defer srv.Close()

	c, err := NewClient(Config{
		APIKey:   "qapi_sk_test",
		Endpoint: srv.URL,
		TenantID: "tenant-123",
	})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var out struct {
		ID string `json:"id"`
	}
	if err := c.Do(context.Background(), http.MethodGet, "/api/v1/keys/abc", nil, &out); err != nil {
		t.Fatalf("Do: %v", err)
	}

	if got := seen.Header.Get("X-Api-Key"); got != "qapi_sk_test" {
		t.Errorf("X-Api-Key = %q", got)
	}
	if got := seen.Header.Get("X-Tenant-Id"); got != "tenant-123" {
		t.Errorf("X-Tenant-Id = %q", got)
	}
	if got := seen.Header.Get("User-Agent"); got != "terraform-provider-quantumapi" {
		t.Errorf("User-Agent = %q", got)
	}
	if out.ID != "abc" {
		t.Errorf("decoded id = %q", out.ID)
	}
}

func TestDo_TypedErrorOn4xx(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"not_found","message":"key does not exist"}`))
	}))
	defer srv.Close()

	c, err := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	err = c.Do(context.Background(), http.MethodGet, "/api/v1/keys/missing", nil, nil)
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("expected IsNotFound true, got %v", err)
	}
}
