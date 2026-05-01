// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/quantumapi/terraform-provider-quantumapi/internal/qapi"
)

// NewKeyResource is the factory used by the provider's Resources() callback.
func NewKeyResource() resource.Resource {
	return &keyResource{}
}

type keyResource struct {
	client *qapi.Client
}

type keyResourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Algorithm   types.String `tfsdk:"algorithm"`
	KeyType     types.String `tfsdk:"key_type"`
	Description types.String `tfsdk:"description"`
	State       types.String `tfsdk:"state"`
	IsActive    types.Bool   `tfsdk:"is_active"`
	Version     types.Int64  `tfsdk:"version"`
	IsDefault   types.Bool   `tfsdk:"is_default"`
	ExpiresAt   types.String `tfsdk:"expires_at"`
	CreatedAt   types.String `tfsdk:"created_at"`
	PublicKey   types.String `tfsdk:"public_key"`
}

func (r *keyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key"
}

func (r *keyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a cryptographic key in QuantumVault. Supports both classical and NIST PQC algorithms (ML-KEM, ML-DSA).",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier of the key (server-assigned).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable name for the key. Unique within the tenant.",
			},
			"algorithm": schema.StringAttribute{
				Required:    true,
				Description: "Algorithm identifier (e.g. `ML-KEM-768`, `ML-DSA-65`, `AES-256-GCM`, `RSA-4096`).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key_type": schema.StringAttribute{
				Required:    true,
				Description: "Key purpose: `symmetric`, `asymmetric-encryption`, `asymmetric-signing`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"description": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional human-readable description.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "Lifecycle state (e.g. `active`, `disabled`, `pending_deletion`).",
			},
			"is_active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the key is currently usable for crypto operations.",
			},
			"version": schema.Int64Attribute{
				Computed:    true,
				Description: "Current version (incremented on rotation).",
			},
			"is_default": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "If true, this key becomes the tenant default for its purpose at creation time.",
			},
			"expires_at": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Expiration timestamp (RFC3339). Empty for non-expiring keys.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
			"public_key": schema.StringAttribute{
				Computed:    true,
				Sensitive:   false,
				Description: "Base64-encoded public key material (asymmetric keys only). Use the `quantumapi_public_key` data source for format options (PEM, JWK, DER).",
			},
		},
	}
}

func (r *keyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*qapi.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected provider data type",
			fmt.Sprintf("expected *qapi.Client, got %T", req.ProviderData),
		)
		return
	}
	r.client = client
}

func (r *keyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreateKeyInput{
		Name:        plan.Name.ValueString(),
		Algorithm:   plan.Algorithm.ValueString(),
		KeyType:     plan.KeyType.ValueString(),
		Description: plan.Description.ValueString(),
		ExpiresAt:   plan.ExpiresAt.ValueString(),
		SetDefault:  plan.IsDefault.ValueBool(),
	}

	out, err := r.client.CreateKey(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapKeyToModel(out))...)
}

func (r *keyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetKey(ctx, state.ID.ValueString(), true)
	if err != nil {
		if qapi.IsNotFound(err) {
			// Drift: key was removed out-of-band. Remove from state so TF
			// re-creates it on the next apply.
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapKeyToModel(out))...)
}

func (r *keyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state keyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.UpdateKeyInput{
		Name:        plan.Name.ValueString(),
		Description: plan.Description.ValueString(),
	}

	out, err := r.client.UpdateKey(ctx, state.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Failed to update key", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapKeyToModel(out))...)
}

func (r *keyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state keyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteKey(ctx, state.ID.ValueString(), false); err != nil {
		// Idempotent delete: ignore 404.
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddError("Failed to delete key", err.Error())
			return
		}
	}
}

// ImportState supports `terraform import quantumapi_key.example <id>`.
func (r *keyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

// mapKeyToModel converts a qapi.Key into the Terraform resource model.
func mapKeyToModel(k *qapi.Key) keyResourceModel {
	m := keyResourceModel{
		ID:          types.StringValue(k.ID),
		Name:        types.StringValue(k.Name),
		Algorithm:   types.StringValue(k.Algorithm),
		KeyType:     types.StringValue(k.KeyType),
		Description: types.StringValue(k.Description),
		State:       types.StringValue(k.State),
		IsActive:    types.BoolValue(k.IsActive),
		Version:     types.Int64Value(int64(k.Version)),
		IsDefault:   types.BoolValue(k.IsDefault),
		CreatedAt:   types.StringValue(k.CreatedAt),
		PublicKey:   types.StringValue(k.PublicKey),
	}
	if k.ExpiresAt != nil {
		m.ExpiresAt = types.StringValue(*k.ExpiresAt)
	} else {
		m.ExpiresAt = types.StringValue("")
	}
	return m
}

// Compile-time interface assertions.
var (
	_ resource.Resource                = &keyResource{}
	_ resource.ResourceWithConfigure   = &keyResource{}
	_ resource.ResourceWithImportState = &keyResource{}
)
