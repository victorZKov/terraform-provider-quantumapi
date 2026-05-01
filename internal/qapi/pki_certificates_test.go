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

func TestIssueCertificate_HappyPath(t *testing.T) {
	t.Parallel()

	var got struct {
		CAID         string   `json:"caId"`
		CommonName   string   `json:"commonName"`
		DNSNames     []string `json:"dnsNames"`
		ValidityDays *int     `json:"validityDays"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/pki/certificates" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &got)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id":"cert1","caId":"ca1","subjectDn":"CN=svc.example",
			"commonName":"svc.example","serialNumber":"AABB",
			"certificatePem":"-----BEGIN CERTIFICATE-----\nABC\n-----END CERTIFICATE-----",
			"privateKeyPem":"-----BEGIN RSA PRIVATE KEY-----\nXYZ\n-----END RSA PRIVATE KEY-----",
			"dnsNames":["svc.example"],"notBefore":"2026-01-01T00:00:00Z",
			"notAfter":"2027-01-01T00:00:00Z","status":"Active",
			"createdAt":"2026-01-01T00:00:00Z"
		}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	days := 365
	out, err := c.IssueCertificate(context.Background(), IssueCertificateInput{
		CAID:         "ca1",
		CommonName:   "svc.example",
		DNSNames:     []string{"svc.example"},
		ValidityDays: &days,
	})
	if err != nil {
		t.Fatalf("IssueCertificate: %v", err)
	}
	if got.CAID != "ca1" || got.CommonName != "svc.example" {
		t.Errorf("unexpected payload: %+v", got)
	}
	if got.ValidityDays == nil || *got.ValidityDays != 365 {
		t.Errorf("validityDays = %v", got.ValidityDays)
	}
	if !strings.Contains(out.PrivateKeyPEM, "PRIVATE KEY") {
		t.Errorf("expected private key returned, got %q", out.PrivateKeyPEM)
	}
}

func TestRevokeCertificate_SendsReason(t *testing.T) {
	t.Parallel()

	var seen struct {
		Reason string `json:"reason"`
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasSuffix(r.URL.Path, "/revoke") {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &seen)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"revoked":true,"serialNumber":"AABB"}`))
	}))
	defer srv.Close()

	c, _ := NewClient(Config{APIKey: "k", Endpoint: srv.URL})
	if err := c.RevokeCertificate(context.Background(), "cert1", "key-compromise"); err != nil {
		t.Fatalf("RevokeCertificate: %v", err)
	}
	if seen.Reason != "key-compromise" {
		t.Errorf("reason = %q", seen.Reason)
	}
}
