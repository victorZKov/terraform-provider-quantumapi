// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateDynamicSecretConfig_HappyPath(t *testing.T) {
	t.Parallel()

	var got struct {
		Name                string `json:"name"`
		BackendType         string `json:"backendType"`
		ConnectionString    string `json:"connectionString"`
		CreationStatement   string `json:"creationStatement"`
		RevocationStatement string `json:"revocationStatement"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/dynamic-secrets" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"cfg1","name":"pg-prod","backendType":"PostgreSql",
			"defaultTtlSeconds":3600,"maxTtlSeconds":86400,"maxLeases":100,
			"isEnabled":true,"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	out, err := c.CreateDynamicSecretConfig(context.Background(), CreateDynamicSecretConfigInput{
		Name:                "pg-prod",
		BackendType:         "PostgreSql",
		ConnectionString:    "Host=db;Username=admin",
		CreationStatement:   "CREATE USER {{name}} WITH PASSWORD '{{password}}';",
		RevocationStatement: "DROP USER {{name}};",
	})
	if err != nil {
		t.Fatalf("CreateDynamicSecretConfig: %v", err)
	}
	if out.ID != "cfg1" {
		t.Errorf("unexpected id: %q", out.ID)
	}
	if got.BackendType != "PostgreSql" {
		t.Errorf("backendType = %q", got.BackendType)
	}
	if got.ConnectionString == "" || got.CreationStatement == "" || got.RevocationStatement == "" {
		t.Errorf("required fields missing in payload: %+v", got)
	}
}

func TestDeleteDynamicSecretConfig_TranslatesActiveLeases400(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"active_leases_exist","message":"3 active lease(s) exist"}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	err := c.DeleteDynamicSecretConfig(context.Background(), "cfg1")
	if err == nil {
		t.Fatal("expected error")
	}
	apiErr, ok := err.(*Error)
	if !ok {
		t.Fatalf("expected *Error, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d", apiErr.StatusCode)
	}
	if apiErr.Code != "active_leases_exist" {
		t.Errorf("code = %q", apiErr.Code)
	}
}
