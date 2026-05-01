// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// SSHCA is the API view of an SSH Certificate Authority. Mirrors SshCaResponse
// in src/backend/platform/src/Mislata.Api/Endpoints/SshCaEndpoints.cs.
type SSHCA struct {
	ID                     string  `json:"id"`
	Name                   string  `json:"name"`
	KeyType                string  `json:"keyType"` // "ed25519" → stored as "ecdsa-p256" by backend
	PublicKey              string  `json:"publicKey"`
	DefaultTTLSeconds      int     `json:"defaultTtlSeconds"`
	MaxTTLSeconds          int     `json:"maxTtlSeconds"`
	IsEnabled              bool    `json:"isEnabled"`
	NextSerialNumber       int64   `json:"nextSerialNumber"`
	ActiveCertificateCount int     `json:"activeCertificateCount"`
	CreatedAt              string  `json:"createdAt"`
	UpdatedAt              *string `json:"updatedAt,omitempty"`
	CreatedBy              *string `json:"createdBy,omitempty"`
}

// CreateSSHCAInput is the payload accepted by POST /api/v1/ssh/ca.
type CreateSSHCAInput struct {
	Name              string  `json:"name"`
	KeyType           *string `json:"keyType,omitempty"`
	DefaultTTLSeconds *int    `json:"defaultTtlSeconds,omitempty"`
	MaxTTLSeconds     *int    `json:"maxTtlSeconds,omitempty"`
}

// UpdateSSHCAInput is the payload accepted by PUT /api/v1/ssh/ca/{id}.
type UpdateSSHCAInput struct {
	DefaultTTLSeconds *int `json:"defaultTtlSeconds,omitempty"`
	MaxTTLSeconds     *int `json:"maxTtlSeconds,omitempty"`
}

// CreateSSHCA provisions a new SSH CA.
func (c *Client) CreateSSHCA(ctx context.Context, in CreateSSHCAInput) (*SSHCA, error) {
	var out SSHCA
	if err := c.Do(ctx, http.MethodPost, "/api/v1/ssh/ca", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetSSHCA fetches an SSH CA by ID.
func (c *Client) GetSSHCA(ctx context.Context, id string) (*SSHCA, error) {
	var out SSHCA
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/ssh/ca/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateSSHCA patches an SSH CA. Only TTL fields are mutable on the backend
// (default_ttl_seconds, max_ttl_seconds).
func (c *Client) UpdateSSHCA(ctx context.Context, id string, in UpdateSSHCAInput) (*SSHCA, error) {
	var out SSHCA
	if err := c.Do(ctx, http.MethodPut, fmt.Sprintf("/api/v1/ssh/ca/%s", id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// EnableSSHCA enables a previously disabled SSH CA.
func (c *Client) EnableSSHCA(ctx context.Context, id string) (*SSHCA, error) {
	var out SSHCA
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/ssh/ca/%s/enable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DisableSSHCA disables an SSH CA. The backend has no DELETE — Terraform
// Delete maps to Disable to keep state consistent.
func (c *Client) DisableSSHCA(ctx context.Context, id string) (*SSHCA, error) {
	var out SSHCA
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/ssh/ca/%s/disable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
