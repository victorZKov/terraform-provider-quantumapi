// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// DynamicSecretConfig is the API view of a dynamic secret backend
// configuration. Mirrors DynamicSecretConfigResponse in
// src/backend/platform/src/Mislata.Api/Endpoints/DynamicSecretEndpoints.cs.
type DynamicSecretConfig struct {
	ID                string  `json:"id"`
	Name              string  `json:"name"`
	BackendType       string  `json:"backendType"` // "PostgreSql" | "MySql" | "MongoDb" | "RabbitMq" | "Custom"
	DefaultTTLSeconds int     `json:"defaultTtlSeconds"`
	MaxTTLSeconds     int     `json:"maxTtlSeconds"`
	MaxLeases         int     `json:"maxLeases"`
	IsEnabled         bool    `json:"isEnabled"`
	CreatedAt         string  `json:"createdAt"`
	UpdatedAt         *string `json:"updatedAt,omitempty"`
	CreatedBy         *string `json:"createdBy,omitempty"`
	ActiveLeaseCount  *int    `json:"activeLeaseCount,omitempty"`
}

// CreateDynamicSecretConfigInput is the payload accepted by
// POST /api/v1/dynamic-secrets.
type CreateDynamicSecretConfigInput struct {
	Name                string `json:"name"`
	BackendType         string `json:"backendType"`
	ConnectionString    string `json:"connectionString"`
	CreationStatement   string `json:"creationStatement"`
	RevocationStatement string `json:"revocationStatement"`
	DefaultTTLSeconds   *int   `json:"defaultTtlSeconds,omitempty"`
	MaxTTLSeconds       *int   `json:"maxTtlSeconds,omitempty"`
	MaxLeases           *int   `json:"maxLeases,omitempty"`
}

// UpdateDynamicSecretConfigInput is the payload accepted by
// PUT /api/v1/dynamic-secrets/{id}.
type UpdateDynamicSecretConfigInput struct {
	DefaultTTLSeconds   *int    `json:"defaultTtlSeconds,omitempty"`
	MaxTTLSeconds       *int    `json:"maxTtlSeconds,omitempty"`
	MaxLeases           *int    `json:"maxLeases,omitempty"`
	CreationStatement   *string `json:"creationStatement,omitempty"`
	RevocationStatement *string `json:"revocationStatement,omitempty"`
}

// CreateDynamicSecretConfig provisions a new dynamic secret backend config.
func (c *Client) CreateDynamicSecretConfig(ctx context.Context, in CreateDynamicSecretConfigInput) (*DynamicSecretConfig, error) {
	var out DynamicSecretConfig
	if err := c.Do(ctx, http.MethodPost, "/api/v1/dynamic-secrets", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetDynamicSecretConfig fetches a config by ID.
func (c *Client) GetDynamicSecretConfig(ctx context.Context, id string) (*DynamicSecretConfig, error) {
	var out DynamicSecretConfig
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/dynamic-secrets/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateDynamicSecretConfig patches an existing config.
func (c *Client) UpdateDynamicSecretConfig(ctx context.Context, id string, in UpdateDynamicSecretConfigInput) (*DynamicSecretConfig, error) {
	var out DynamicSecretConfig
	if err := c.Do(ctx, http.MethodPut, fmt.Sprintf("/api/v1/dynamic-secrets/%s", id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteDynamicSecretConfig removes a config. The backend rejects this with
// 400 if any active leases exist.
func (c *Client) DeleteDynamicSecretConfig(ctx context.Context, id string) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/dynamic-secrets/%s", id), nil, nil)
}

// EnableDynamicSecretConfig enables a previously disabled config.
func (c *Client) EnableDynamicSecretConfig(ctx context.Context, id string) (*DynamicSecretConfig, error) {
	var out DynamicSecretConfig
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/dynamic-secrets/%s/enable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DisableDynamicSecretConfig disables a config without deleting it.
func (c *Client) DisableDynamicSecretConfig(ctx context.Context, id string) (*DynamicSecretConfig, error) {
	var out DynamicSecretConfig
	if err := c.Do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/dynamic-secrets/%s/disable", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
