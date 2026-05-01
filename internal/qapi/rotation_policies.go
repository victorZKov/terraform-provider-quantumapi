// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package qapi

import (
	"context"
	"fmt"
	"net/http"
)

// RotationPolicy is the API view of a scheduled rotation policy attached to a
// key or secret. Mirrors RotationPolicyResponse in
// src/backend/platform/src/Mislata.Api/Endpoints/RotationPolicyEndpoints.cs.
type RotationPolicy struct {
	ID               string  `json:"id"`
	Name             string  `json:"name"`
	TargetType       string  `json:"targetType"` // "CryptoKey" | "Secret"
	TargetID         string  `json:"targetId"`
	Frequency        string  `json:"frequency"` // "Daily" | "Weekly" | "Monthly" | "Quarterly" | "Yearly"
	IsEnabled        bool    `json:"isEnabled"`
	LastRotatedAt    *string `json:"lastRotatedAt,omitempty"`
	NextRotationAt   *string `json:"nextRotationAt,omitempty"`
	WebhookURL       *string `json:"webhookUrl,omitempty"`
	NotifyOnRotation bool    `json:"notifyOnRotation"`
	RotationCount    int     `json:"rotationCount"`
	LastError        *string `json:"lastError,omitempty"`
	CreatedAt        string  `json:"createdAt"`
	UpdatedAt        *string `json:"updatedAt,omitempty"`
	CreatedBy        *string `json:"createdBy,omitempty"`
}

// CreateRotationPolicyInput is the payload accepted by
// POST /api/v1/rotation-policies.
type CreateRotationPolicyInput struct {
	Name             string  `json:"name"`
	TargetType       string  `json:"targetType"`
	TargetID         string  `json:"targetId"`
	Frequency        string  `json:"frequency"`
	WebhookURL       *string `json:"webhookUrl,omitempty"`
	NotifyOnRotation *bool   `json:"notifyOnRotation,omitempty"`
}

// UpdateRotationPolicyInput is the payload accepted by
// PUT /api/v1/rotation-policies/{id}.
type UpdateRotationPolicyInput struct {
	Name             *string `json:"name,omitempty"`
	Frequency        *string `json:"frequency,omitempty"`
	WebhookURL       *string `json:"webhookUrl,omitempty"`
	NotifyOnRotation *bool   `json:"notifyOnRotation,omitempty"`
	IsEnabled        *bool   `json:"isEnabled,omitempty"`
}

// CreateRotationPolicy provisions a new rotation policy on a key or secret.
func (c *Client) CreateRotationPolicy(ctx context.Context, in CreateRotationPolicyInput) (*RotationPolicy, error) {
	var out RotationPolicy
	if err := c.Do(ctx, http.MethodPost, "/api/v1/rotation-policies", in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// GetRotationPolicy fetches a rotation policy by ID.
func (c *Client) GetRotationPolicy(ctx context.Context, id string) (*RotationPolicy, error) {
	var out RotationPolicy
	if err := c.Do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/rotation-policies/%s", id), nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// UpdateRotationPolicy patches an existing rotation policy. The backend uses
// PUT semantics with all-optional fields.
func (c *Client) UpdateRotationPolicy(ctx context.Context, id string, in UpdateRotationPolicyInput) (*RotationPolicy, error) {
	var out RotationPolicy
	if err := c.Do(ctx, http.MethodPut, fmt.Sprintf("/api/v1/rotation-policies/%s", id), in, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// DeleteRotationPolicy removes a rotation policy.
func (c *Client) DeleteRotationPolicy(ctx context.Context, id string) error {
	return c.Do(ctx, http.MethodDelete, fmt.Sprintf("/api/v1/rotation-policies/%s", id), nil, nil)
}
