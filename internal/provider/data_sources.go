// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/quantumapi/terraform-provider-quantumapi/internal/qapi"
)

// ============================================================================
// data "quantumapi_key"
// ============================================================================

func NewKeyDataSource() datasource.DataSource { return &keyDataSource{} }

type keyDataSource struct{ client *qapi.Client }

type keyDataSourceModel struct {
	ID          types.String `tfsdk:"id"`
	Name        types.String `tfsdk:"name"`
	Algorithm   types.String `tfsdk:"algorithm"`
	KeyType     types.String `tfsdk:"key_type"`
	State       types.String `tfsdk:"state"`
	IsActive    types.Bool   `tfsdk:"is_active"`
	Version     types.Int64  `tfsdk:"version"`
	IsDefault   types.Bool   `tfsdk:"is_default"`
	ExpiresAt   types.String `tfsdk:"expires_at"`
	CreatedAt   types.String `tfsdk:"created_at"`
	Description types.String `tfsdk:"description"`
}

func (d *keyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key"
}

func (d *keyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Reads a key by ID without including the public key material. Use `quantumapi_public_key` for that.",
		Attributes: map[string]schema.Attribute{
			"id":          schema.StringAttribute{Required: true, Description: "Key ID."},
			"name":        schema.StringAttribute{Computed: true},
			"algorithm":   schema.StringAttribute{Computed: true},
			"key_type":    schema.StringAttribute{Computed: true},
			"state":       schema.StringAttribute{Computed: true},
			"is_active":   schema.BoolAttribute{Computed: true},
			"version":     schema.Int64Attribute{Computed: true},
			"is_default":  schema.BoolAttribute{Computed: true},
			"expires_at":  schema.StringAttribute{Computed: true},
			"created_at":  schema.StringAttribute{Computed: true},
			"description": schema.StringAttribute{Computed: true},
		},
	}
}

func (d *keyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*qapi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *qapi.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *keyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state keyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	out, err := d.client.GetKey(ctx, state.ID.ValueString(), false)
	if err != nil {
		resp.Diagnostics.AddError("Failed to read key", err.Error())
		return
	}
	state.Name = types.StringValue(out.Name)
	state.Algorithm = types.StringValue(out.Algorithm)
	state.KeyType = types.StringValue(out.KeyType)
	state.State = types.StringValue(out.State)
	state.IsActive = types.BoolValue(out.IsActive)
	state.Version = types.Int64Value(int64(out.Version))
	state.IsDefault = types.BoolValue(out.IsDefault)
	state.CreatedAt = types.StringValue(out.CreatedAt)
	state.Description = types.StringValue(out.Description)
	if out.ExpiresAt != nil {
		state.ExpiresAt = types.StringValue(*out.ExpiresAt)
	} else {
		state.ExpiresAt = types.StringValue("")
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// ============================================================================
// data "quantumapi_public_key"
// ============================================================================

func NewPublicKeyDataSource() datasource.DataSource { return &publicKeyDataSource{} }

type publicKeyDataSource struct{ client *qapi.Client }

type publicKeyDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Format    types.String `tfsdk:"format"`
	PublicKey types.String `tfsdk:"public_key"`
}

func (d *publicKeyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_public_key"
}

func (d *publicKeyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Exports the public key of an asymmetric QuantumVault key in the requested format.",
		Attributes: map[string]schema.Attribute{
			"id":         schema.StringAttribute{Required: true, Description: "Key ID."},
			"format":     schema.StringAttribute{Optional: true, Description: "One of `pem` (default), `der`, `jwk`."},
			"public_key": schema.StringAttribute{Computed: true, Description: "Encoded public key material."},
		},
	}
}

func (d *publicKeyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*qapi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *qapi.Client, got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *publicKeyDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var state publicKeyDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	format := state.Format.ValueString()
	if format == "" {
		format = "pem"
	}
	pub, err := d.client.ExportPublicKey(ctx, state.ID.ValueString(), format)
	if err != nil {
		resp.Diagnostics.AddError("Failed to export public key", err.Error())
		return
	}
	state.Format = types.StringValue(format)
	state.PublicKey = types.StringValue(pub)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

// Compile-time assertions.
var (
	_ datasource.DataSource              = &keyDataSource{}
	_ datasource.DataSourceWithConfigure = &keyDataSource{}
	_ datasource.DataSource              = &publicKeyDataSource{}
	_ datasource.DataSourceWithConfigure = &publicKeyDataSource{}
)
