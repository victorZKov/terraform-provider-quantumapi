// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// APIKey is the metadata view of a tenant API key.
type APIKey struct {
	ID                 string   `json:"id"`
	Name               string   `json:"name"`
	Prefix             string   `json:"prefix"`
	Scopes             []string `json:"scopes"`
	RateLimitPerMinute *int     `json:"rateLimitPerMinute,omitempty"`
	IsActive           bool     `json:"isActive"`
	CreatedAt          string   `json:"createdAt"`
	ExpiresAt          *string  `json:"expiresAt,omitempty"`
	Environment        *string  `json:"environment,omitempty"`
	AllowedIPs         []string `json:"allowedIps,omitempty"`
	AllowedReferrers   []string `json:"allowedReferrers,omitempty"`
}

// CreateAPIKeyInput is the payload for POST /api/v1/api-keys.
type CreateAPIKeyInput struct {
	Name               string   `json:"name"`
	Scopes             []string `json:"scopes,omitempty"`
	RateLimitPerMinute *int     `json:"rateLimitPerMinute,omitempty"`
	ExpiresAt          string   `json:"expiresAt,omitempty"`
	AllowedIPs         []string `json:"allowedIps,omitempty"`
	Environment        string   `json:"environment,omitempty"`
	AllowedReferrers   []string `json:"allowedReferrers,omitempty"`
}

// CreateAPIKeyOutput is the response, which includes the once-only plaintext key.
type CreateAPIKeyOutput struct {
	ID        string   `json:"id"`
	APIKey    string   `json:"apiKey"`
	Prefix    string   `json:"prefix"`
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"`
	CreatedAt string   `json:"createdAt"`
	ExpiresAt *string  `json:"expiresAt,omitempty"`
}

// CreateAPIKey provisions a new API key. The returned `APIKey` plaintext is
// only available on creation.
func (c *Client) CreateAPIKey(ctx context.Context, in CreateAPIKeyInput) (*CreateAPIKeyOutput, error) {
	var out CreateAPIKeyOutput
	if err := c.Do(ctx, http.MethodPost, "/api/v1/api-keys", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetAPIKey fetches an API key by ID (metadata only — the plaintext is never
// returned again).
func (c *Client) GetAPIKey(ctx context.Context, id string) (*APIKey, error) {
	var out APIKey
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/api-keys/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// RevokeAPIKey revokes an API key. The platform's standard delete pattern is a
// POST to /revoke; we keep that wire-compatible here.
func (c *Client) RevokeAPIKey(ctx context.Context, id string) error {
	return c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/api-keys/%s/revoke", id), nil, nil)
}

// UpdateAPIKeyInput is the payload accepted by PATCH /api/v1/api-keys/{id}.
//
// The backend treats nil/null as "no change". Empty slices are NOT a no-op:
// they instruct the backend to clear the corresponding allow-list (see the
// `_clear` flags in the .NET UpdateApiKeyRequest record); this client always
// emits the field when set, so the backend's empty-list-clears semantics apply.
type UpdateAPIKeyInput struct {
	Name                *string  `json:"name,omitempty"`
	Scopes              []string `json:"scopes,omitempty"`
	RateLimitPerMinute  *int     `json:"rateLimitPerMinute,omitempty"`
	ExpiresAt           *string  `json:"expiresAt,omitempty"`
	IsFavorite          *bool    `json:"isFavorite,omitempty"`
	Labels              []string `json:"labels,omitempty"`
	AllowedIPs          []string `json:"allowedIps,omitempty"`
	Environment         *string  `json:"environment,omitempty"`
	AllowedReferrers    []string `json:"allowedReferrers,omitempty"`
	AutoRotate          *bool    `json:"autoRotate,omitempty"`
	AutoRotateGraceDays *int     `json:"autoRotateGraceDays,omitempty"`
}

// UpdateAPIKey patches the metadata of an existing API key.
func (c *Client) UpdateAPIKey(ctx context.Context, id string, in UpdateAPIKeyInput) (*APIKey, error) {
	var out APIKey
	if err := c.Do(ctx, http.MethodPatch, fmt.Sprintf("/api/v1/api-keys/%s", id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
