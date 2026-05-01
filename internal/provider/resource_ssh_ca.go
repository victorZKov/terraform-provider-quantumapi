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

// NewSSHCAResource returns a Terraform Resource for quantumapi_ssh_ca.
func NewSSHCAResource() resource.Resource { return &sshCAResource{} }

type sshCAResource struct{ client *qapi.Client }

type sshCAResourceModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	KeyType           types.String `tfsdk:"key_type"`
	DefaultTTLSeconds types.Int64  `tfsdk:"default_ttl_seconds"`
	MaxTTLSeconds     types.Int64  `tfsdk:"max_ttl_seconds"`

	// Computed
	PublicKey              types.String `tfsdk:"public_key"`
	IsEnabled              types.Bool   `tfsdk:"is_enabled"`
	NextSerialNumber       types.Int64  `tfsdk:"next_serial_number"`
	ActiveCertificateCount types.Int64  `tfsdk:"active_certificate_count"`
	CreatedAt              types.String `tfsdk:"created_at"`
}

func (r *sshCAResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ssh_ca"
}

func (r *sshCAResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an SSH Certificate Authority. The CA signs SSH user keys " +
			"so servers configured with `TrustedUserCAKeys` can authenticate them. " +
			"The private key is generated server-side and stored encrypted at rest.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Server-assigned SSH CA ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable name. Unique within the tenant.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key_type": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "CA key algorithm: `ed25519` (alias of `ecdsa-p256`), `ecdsa-p256`, " +
					"`ecdsa-p384`, or `rsa-4096`. Defaults to `ed25519`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"default_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Default certificate lifetime in seconds. Defaults to 28800 (8h).",
			},
			"max_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum certificate lifetime in seconds. Defaults to 86400 (24h).",
			},
			"public_key": schema.StringAttribute{
				Computed:    true,
				Description: "OpenSSH-format public key. Add this to your servers' `TrustedUserCAKeys`.",
			},
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the CA is currently enabled.",
			},
			"next_serial_number": schema.Int64Attribute{
				Computed:    true,
				Description: "Next serial number to be allocated when signing.",
			},
			"active_certificate_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Number of non-revoked certificates issued by this CA.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
		},
	}
}

func (r *sshCAResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*qapi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *qapi.Client, got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *sshCAResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sshCAResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreateSSHCAInput{Name: plan.Name.ValueString()}
	if !plan.KeyType.IsNull() && !plan.KeyType.IsUnknown() && plan.KeyType.ValueString() != "" {
		v := plan.KeyType.ValueString()
		in.KeyType = &v
	}
	if !plan.DefaultTTLSeconds.IsNull() && !plan.DefaultTTLSeconds.IsUnknown() {
		v := int(plan.DefaultTTLSeconds.ValueInt64())
		in.DefaultTTLSeconds = &v
	}
	if !plan.MaxTTLSeconds.IsNull() && !plan.MaxTTLSeconds.IsUnknown() {
		v := int(plan.MaxTTLSeconds.ValueInt64())
		in.MaxTTLSeconds = &v
	}

	out, err := r.client.CreateSSHCA(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapSSHCAToModel(out))...)
}

func (r *sshCAResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sshCAResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetSSHCA(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapSSHCAToModel(out))...)
}

func (r *sshCAResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state sshCAResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.UpdateSSHCAInput{}
	if !plan.DefaultTTLSeconds.IsNull() && !plan.DefaultTTLSeconds.IsUnknown() {
		v := int(plan.DefaultTTLSeconds.ValueInt64())
		in.DefaultTTLSeconds = &v
	}
	if !plan.MaxTTLSeconds.IsNull() && !plan.MaxTTLSeconds.IsUnknown() {
		v := int(plan.MaxTTLSeconds.ValueInt64())
		in.MaxTTLSeconds = &v
	}

	out, err := r.client.UpdateSSHCA(ctx, state.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapSSHCAToModel(out))...)
}

func (r *sshCAResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sshCAResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Backend has no DELETE — disable instead.
	if _, err := r.client.DisableSSHCA(ctx, state.ID.ValueString()); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddWarning(
				"SSH CA disable on delete failed",
				"Could not disable SSH CA on destroy. The CA may remain enabled in the platform: "+err.Error())
		}
	}
}

func (r *sshCAResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func mapSSHCAToModel(c *qapi.SSHCA) sshCAResourceModel {
	return sshCAResourceModel{
		ID:                     types.StringValue(c.ID),
		Name:                   types.StringValue(c.Name),
		KeyType:                types.StringValue(c.KeyType),
		PublicKey:              types.StringValue(c.PublicKey),
		DefaultTTLSeconds:      types.Int64Value(int64(c.DefaultTTLSeconds)),
		MaxTTLSeconds:          types.Int64Value(int64(c.MaxTTLSeconds)),
		IsEnabled:              types.BoolValue(c.IsEnabled),
		NextSerialNumber:       types.Int64Value(c.NextSerialNumber),
		ActiveCertificateCount: types.Int64Value(int64(c.ActiveCertificateCount)),
		CreatedAt:              types.StringValue(c.CreatedAt),
	}
}

var (
	_ resource.Resource                = &sshCAResource{}
	_ resource.ResourceWithConfigure   = &sshCAResource{}
	_ resource.ResourceWithImportState = &sshCAResource{}
)
