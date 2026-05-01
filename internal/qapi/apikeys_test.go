// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateAPIKey_PatchesOnlyDirtyFields(t *testing.T) {
	t.Parallel()

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("expected PATCH, got %s", r.Method)
		}
		if !strings.HasPrefix(r.URL.Path, "/api/v1/api-keys/") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"key1","name":"renamed","prefix":"qapi_sk_abc",
			"scopes":["secrets:read"],"isActive":true,
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	newName := "renamed"
	out, err := c.UpdateAPIKey(context.Background(), "key1", UpdateAPIKeyInput{
		Name:   &newName,
		Scopes: []string{"secrets:read"},
	})
	if err != nil {
		t.Fatalf("UpdateAPIKey: %v", err)
	}
	if out.Name != "renamed" {
		t.Errorf("name = %q", out.Name)
	}
	// Payload should contain only the patched fields.
	if got["name"] != "renamed" {
		t.Errorf("name in payload = %v", got["name"])
	}
	if _, present := got["rateLimitPerMinute"]; present {
		t.Errorf("expected omitempty to drop rateLimitPerMinute, got %v", got["rateLimitPerMinute"])
	}
}
