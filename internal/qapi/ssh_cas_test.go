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

func TestCreateSSHCA_HappyPath(t *testing.T) {
	t.Parallel()

	var got struct {
		Name              string `json:"name"`
		KeyType           string `json:"keyType"`
		DefaultTTLSeconds *int   `json:"defaultTtlSeconds"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/ssh/ca" {
			t.Errorf("unexpected path: %s (route should be singular 'ca')", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"sshca1","name":"prod","keyType":"ecdsa-p256",
			"publicKey":"ecdsa-sha2-nistp256 AAAA prod",
			"defaultTtlSeconds":28800,"maxTtlSeconds":86400,
			"isEnabled":true,"nextSerialNumber":1,
			"activeCertificateCount":0,"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	keyType := "ed25519"
	ttl := 7200
	out, err := c.CreateSSHCA(context.Background(), CreateSSHCAInput{
		Name:              "prod",
		KeyType:           &keyType,
		DefaultTTLSeconds: &ttl,
	})
	if err != nil {
		t.Fatalf("CreateSSHCA: %v", err)
	}
	if out.ID == "" || out.PublicKey == "" {
		t.Errorf("unexpected response: %+v", out)
	}
	if got.KeyType != "ed25519" {
		t.Errorf("keyType sent = %q", got.KeyType)
	}
	if got.DefaultTTLSeconds == nil || *got.DefaultTTLSeconds != 7200 {
		t.Errorf("defaultTtlSeconds = %v", got.DefaultTTLSeconds)
	}
}

func TestUpdateSSHCA_OnlyTTLs(t *testing.T) {
	t.Parallel()

	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"sshca1","name":"prod","keyType":"ecdsa-p256",
			"publicKey":"AAAA","defaultTtlSeconds":3600,"maxTtlSeconds":7200,
			"isEnabled":true,"nextSerialNumber":2,"activeCertificateCount":0,
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	def := 3600
	mx := 7200
	if _, err := c.UpdateSSHCA(context.Background(), "sshca1", UpdateSSHCAInput{
		DefaultTTLSeconds: &def,
		MaxTTLSeconds:     &mx,
	}); err != nil {
		t.Fatalf("UpdateSSHCA: %v", err)
	}
	// Make sure we didn't accidentally send `name` or `keyType`.
	if _, ok := got["name"]; ok {
		t.Errorf("payload contains forbidden 'name': %v", got)
	}
	if _, ok := got["keyType"]; ok {
		t.Errorf("payload contains forbidden 'keyType': %v", got)
	}
}
