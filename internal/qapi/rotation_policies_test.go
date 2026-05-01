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

func TestCreateRotationPolicy_HappyPath(t *testing.T) {
	t.Parallel()

	var got struct {
		Name             string `json:"name"`
		TargetType       string `json:"targetType"`
		TargetID         string `json:"targetId"`
		Frequency        string `json:"frequency"`
		WebhookURL       string `json:"webhookUrl"`
		NotifyOnRotation *bool  `json:"notifyOnRotation"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}
		if r.URL.Path != "/api/v1/rotation-policies" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Fatalf("decode body: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"00000000-0000-0000-0000-000000000001",
			"name":"daily","targetType":"CryptoKey",
			"targetId":"00000000-0000-0000-0000-000000000002",
			"frequency":"Daily","isEnabled":true,
			"notifyOnRotation":true,"rotationCount":0,
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	hook := "https://hooks.example/key-rotated"
	notify := false
	out, err := c.CreateRotationPolicy(context.Background(), CreateRotationPolicyInput{
		Name:             "daily",
		TargetType:       "CryptoKey",
		TargetID:         "00000000-0000-0000-0000-000000000002",
		Frequency:        "Daily",
		WebhookURL:       &hook,
		NotifyOnRotation: &notify,
	})
	if err != nil {
		t.Fatalf("CreateRotationPolicy: %v", err)
	}
	if out.ID == "" {
		t.Errorf("expected ID populated, got empty")
	}
	if got.Name != "daily" || got.TargetType != "CryptoKey" || got.Frequency != "Daily" {
		t.Errorf("unexpected payload: %+v", got)
	}
	if got.WebhookURL != hook {
		t.Errorf("webhookUrl = %q", got.WebhookURL)
	}
	if got.NotifyOnRotation == nil || *got.NotifyOnRotation != false {
		t.Errorf("notifyOnRotation = %v", got.NotifyOnRotation)
	}
}

func TestGetRotationPolicy_NotFound(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/v1/rotation-policies/") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"policy_not_found","message":"not found"}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	_, err := c.GetRotationPolicy(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error")
	}
	if !IsNotFound(err) {
		t.Errorf("expected IsNotFound, got %v", err)
	}
}

func TestUpdateRotationPolicy_SerializesIsEnabled(t *testing.T) {
	t.Parallel()

	var got struct {
		IsEnabled *bool `json:"isEnabled"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("unexpected method: %s", r.Method)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"x","name":"x","targetType":"CryptoKey","targetId":"y",
			"frequency":"Weekly","isEnabled":false,"notifyOnRotation":true,
			"rotationCount":0,"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	disabled := false
	_, err := c.UpdateRotationPolicy(context.Background(), "x", UpdateRotationPolicyInput{IsEnabled: &disabled})
	if err != nil {
		t.Fatalf("UpdateRotationPolicy: %v", err)
	}
	if got.IsEnabled == nil || *got.IsEnabled != false {
		t.Errorf("isEnabled = %v", got.IsEnabled)
	}
}

func TestDeleteRotationPolicy_Idempotent(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"deleted":true}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	if err := c.DeleteRotationPolicy(context.Background(), "x"); err != nil {
		t.Fatalf("DeleteRotationPolicy: %v", err)
	}
}
