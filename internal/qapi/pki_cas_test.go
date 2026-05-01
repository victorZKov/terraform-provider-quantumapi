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

func TestCreatePKICA_HappyPath(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/pki/ca" {
			t.Errorf("unexpected path: %s (route should be singular 'ca')", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Errorf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"ca1","name":"acme-root","subjectDn":"CN=acme-root",
			"serialNumber":"AABB","isRoot":true,"notBefore":"2026-01-01T00:00:00Z",
			"notAfter":"2036-01-01T00:00:00Z","isEnabled":true,"isExpired":false,
			"crlNumber":1,"activeCertificateCount":0,
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	out, err := c.CreatePKICA(context.Background(), CreatePKICAInput{Name: "acme-root"})
	if err != nil {
		t.Fatalf("CreatePKICA: %v", err)
	}
	if out.ID != "ca1" || !out.IsRoot {
		t.Errorf("unexpected response: %+v", out)
	}
}

func TestGetPKICACertificatePEM_ReturnsRawBody(t *testing.T) {
	t.Parallel()

	pem := "-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----\n"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/cert") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/x-pem-file")
		_, _ = w.Write([]byte(pem))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	got, err := c.GetPKICACertificatePEM(context.Background(), "ca1")
	if err != nil {
		t.Fatalf("GetPKICACertificatePEM: %v", err)
	}
	if got != pem {
		t.Errorf("got = %q; want %q", got, pem)
	}
}

func TestEnableDisablePKICA(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/enable") && !strings.HasSuffix(r.URL.Path, "/disable") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"ca1","name":"acme","subjectDn":"CN=acme","serialNumber":"AA",
			"isRoot":true,"notBefore":"2026-01-01T00:00:00Z","notAfter":"2036-01-01T00:00:00Z",
			"isEnabled":true,"isExpired":false,"crlNumber":1,"activeCertificateCount":0,
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	if _, err := c.EnablePKICA(context.Background(), "ca1"); err != nil {
		t.Fatalf("EnablePKICA: %v", err)
	}
	if _, err := c.DisablePKICA(context.Background(), "ca1"); err != nil {
		t.Fatalf("DisablePKICA: %v", err)
	}
}
