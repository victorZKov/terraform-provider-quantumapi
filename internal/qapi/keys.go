// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// Key mirrors the SecretResponse / KeyResponse shape returned by the platform.
type Key struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Algorithm   string  `json:"algorithm"`
	KeyType     string  `json:"keyType"`
	State       string  `json:"state"`
	IsActive    bool    `json:"isActive"`
	Version     int     `json:"version"`
	IsDefault   bool    `json:"isDefault"`
	ExpiresAt   *string `json:"expiresAt,omitempty"`
	CreatedAt   string  `json:"createdAt"`
	PublicKey   string  `json:"publicKey,omitempty"`
	Description string  `json:"description,omitempty"`
}

// CreateKeyInput is the payload accepted by POST /api/v1/keys.
type CreateKeyInput struct {
	Name        string `json:"name"`
	Algorithm   string `json:"algorithm"`
	KeyType     string `json:"keyType"`
	Description string `json:"description,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
	SetDefault  bool   `json:"setDefault,omitempty"`
}

// UpdateKeyInput is the payload accepted by PATCH /api/v1/keys/{id}.
type UpdateKeyInput struct {
	Name        string `json:"name,omitempty"`
	Description string `json:"description,omitempty"`
	State       string `json:"state,omitempty"`
}

// CreateKey provisions a new cryptographic key.
func (c *Client) CreateKey(ctx context.Context, in CreateKeyInput) (*Key, error) {
	var out Key
	if err := c.Do(ctx, http.MethodPost, "/api/v1/keys", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetKey fetches a key by ID. include_public_key=true is required to populate
// the PublicKey field.
func (c *Client) GetKey(ctx context.Context, id string, includePublic bool) (*Key, error) {
	path := fmt.Sprintf("/api/v1/keys/%s", id)
	if includePublic {
		path += "?include_public_key=true"
	}
	var out Key
	if err := c.Do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateKey patches the metadata of an existing key.
func (c *Client) UpdateKey(ctx context.Context, id string, in UpdateKeyInput) (*Key, error) {
	var out Key
	if err := c.Do(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/keys/%s", id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteKey deletes (soft-deletes) a key. force=true bypasses the grace period.
func (c *Client) DeleteKey(ctx context.Context, id string, force bool) error {
	path := fmt.Sprintf("/api/v1/keys/%s", id)
	if force {
		path += "?force=true"
	}
	return c.Do(ctx, http.MethodDelete, path, nil, nil)
}

// ExportPublicKey returns the public key in the requested wire format.
// format is one of: "pem", "der", "jwk".
func (c *Client) ExportPublicKey(ctx context.Context, id, format string) (string, error) {
	if format == "" {
		format = "pem"
	}
	path := fmt.Sprintf("/api/v1/keys/%s/public-key?format=%s", id, format)
	var out struct {
		PublicKey string `json:"publicKey"`
	}
	if err := c.Do(ctx, http.MethodGet, path, nil, &out); err != nil {
		return "", err
	}
	return out.PublicKey, nil
}
