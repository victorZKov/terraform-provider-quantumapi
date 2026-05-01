// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// PKICA is the API view of a tenant Certificate Authority. Mirrors
// CaResponse in
// src/backend/platform/src/Mislata.Api/Endpoints/CertificateEndpoints.cs.
type PKICA struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	SubjectDN              string  `json:"subjectDn"`
	SerialNumber           string  `json:"serialNumber"`
	IsRoot                 bool    `json:"isRoot"`
	ParentCAID             *string `json:"parentCaId,omitempty"`
	NotBefore              string  `json:"notBefore"`
	NotAfter               string  `json:"notAfter"`
	IsEnabled              bool    `json:"isEnabled"`
	IsExpired              bool    `json:"isExpired"`
	CRLNumber              int64   `json:"crlNumber"`
	CRLPublishedAt         *string `json:"crlPublishedAt,omitempty"`
	ActiveCertificateCount int     `json:"activeCertificateCount"`
	CreatedAt              string  `json:"createdAt"`
	UpdatedAt              *string `json:"updatedAt,omitempty"`
	CreatedBy              *string `json:"createdBy,omitempty"`
}

// CreatePKICAInput is the payload accepted by POST /api/v1/pki/ca.
type CreatePKICAInput struct {
	Name          string  `json:"name"`
	SubjectDN     *string `json:"subjectDn,omitempty"`
	Organization  *string `json:"organization,omitempty"`
	Country       *string `json:"country,omitempty"`
	ParentCAID    *string `json:"parentCaId,omitempty"`
	KeySize       *int    `json:"keySize,omitempty"`
	ValidityYears *int    `json:"validityYears,omitempty"`
}

// CreatePKICA provisions a root or intermediate CA.
func (c *Client) CreatePKICA(ctx context.Context, in CreatePKICAInput) (*PKICA, error) {
	var out PKICA
	if err := c.Do(ctx, http.MethodPost, "/api/v1/pki/ca", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPKICA fetches a CA by ID.
func (c *Client) GetPKICA(ctx context.Context, id string) (*PKICA, error) {
	var out PKICA
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/pki/ca/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetPKICACertificatePEM returns the raw PEM-encoded CA certificate from
// /api/v1/pki/ca/{id}/cert. The endpoint returns text/x-pem-file directly.
func (c *Client) GetPKICACertificatePEM(ctx context.Context, id string) (string, error) {
	pem, err := c.DoRaw(ctx, http.MethodGet, fmt.Sprintf("/api/v1/pki/ca/%s/cert", id), nil)
	if err != nil {
		return "", err
	}
	return pem, nil
}

// EnablePKICA enables a previously disabled CA.
func (c *Client) EnablePKICA(ctx context.Context, id string) (*PKICA, error) {
	var out PKICA
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/pki/ca/%s/enable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DisablePKICA disables a CA. The backend has no DELETE endpoint for CAs —
// Terraform Delete maps to Disable to keep the state consistent.
func (c *Client) DisablePKICA(ctx context.Context, id string) (*PKICA, error) {
	var out PKICA
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/pki/ca/%s/disable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
