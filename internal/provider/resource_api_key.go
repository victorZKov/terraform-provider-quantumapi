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

// NewAPIKeyResource is the factory used by the provider's Resources() callback.
func NewAPIKeyResource() resource.Resource {
	return &apiKeyResource{}
}

type apiKeyResource struct {
	client *qapi.Client
}

type apiKeyResourceModel struct {
	ID                 types.String `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Scopes             types.List   `tfsdk:"scopes"`
	RateLimitPerMinute types.Int64  `tfsdk:"rate_limit_per_minute"`
	ExpiresAt          types.String `tfsdk:"expires_at"`
	AllowedIPs         types.List   `tfsdk:"allowed_ips"`
	Environment        types.String `tfsdk:"environment"`
	AllowedReferrers   types.List   `tfsdk:"allowed_referrers"`

	// Computed
	Prefix    types.String `tfsdk:"prefix"`
	APIKey    types.String `tfsdk:"api_key"` // sensitive, returned once
	IsActive  types.Bool   `tfsdk:"is_active"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func (r *apiKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_api_key"
}

func (r *apiKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a tenant-level API key. The plaintext key is only available at creation time and is stored in Terraform state — protect your state backend accordingly.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Unique identifier of the API key.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable name.",
			},
			"scopes": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Computed:    true,
				Description: "List of OAuth-style scopes (e.g. `secrets:read`, `keys:write`).",
			},
			"rate_limit_per_minute": schema.Int64Attribute{
				Optional:    true,
				Description: "Optional per-key rate limit. Falls back to the plan default when null.",
			},
			"expires_at": schema.StringAttribute{
				Optional:    true,
				Description: "Expiration timestamp (RFC3339). Empty for non-expiring keys.",
			},
			"allowed_ips": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "List of allowed CIDRs / IPs. Empty list means no IP restriction.",
			},
			"environment": schema.StringAttribute{
				Optional:    true,
				Description: "Free-form environment tag (e.g. `prod`, `staging`).",
			},
			"allowed_referrers": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "List of allowed HTTP referrer domains for browser-side use.",
			},
			"prefix": schema.StringAttribute{
				Computed:    true,
				Description: "Public prefix of the key (e.g. `qapi_sk_abc12345`).",
			},
			"api_key": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "The plaintext API key. ONLY available at creation; subsequent reads return the value already in state.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"is_active": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the key is currently active.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
		},
	}
}

func (r *apiKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*qapi.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data type", fmt.Sprintf("expected *qapi.Client, got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *apiKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan apiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scopes, d := stringListToSlice(ctx, plan.Scopes)
	resp.Diagnostics.Append(d...)
	allowedIPs, d := stringListToSlice(ctx, plan.AllowedIPs)
	resp.Diagnostics.Append(d...)
	allowedReferrers, d := stringListToSlice(ctx, plan.AllowedReferrers)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreateAPIKeyInput{
		Name:             plan.Name.ValueString(),
		Scopes:           scopes,
		ExpiresAt:        plan.ExpiresAt.ValueString(),
		AllowedIPs:       allowedIPs,
		Environment:      plan.Environment.ValueString(),
		AllowedReferrers: allowedReferrers,
	}
	if !plan.RateLimitPerMinute.IsNull() && !plan.RateLimitPerMinute.IsUnknown() {
		v := int(plan.RateLimitPerMinute.ValueInt64())
		in.RateLimitPerMinute = &v
	}

	out, err := r.client.CreateAPIKey(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Failed to create API key", err.Error())
		return
	}

	scopesList, d := sliceToStringList(ctx, out.Scopes)
	resp.Diagnostics.Append(d...)

	state := plan
	state.ID = types.StringValue(out.ID)
	state.Prefix = types.StringValue(out.Prefix)
	state.APIKey = types.StringValue(out.APIKey)
	state.CreatedAt = types.StringValue(out.CreatedAt)
	state.IsActive = types.BoolValue(true)
	state.Scopes = scopesList
	if out.ExpiresAt != nil {
		state.ExpiresAt = types.StringValue(*out.ExpiresAt)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *apiKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state apiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetAPIKey(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read API key", err.Error())
		return
	}

	scopes, d := sliceToStringList(ctx, out.Scopes)
	resp.Diagnostics.Append(d...)
	allowedIPs, d := sliceToStringList(ctx, out.AllowedIPs)
	resp.Diagnostics.Append(d...)
	allowedReferrers, d := sliceToStringList(ctx, out.AllowedReferrers)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	state.Name = types.StringValue(out.Name)
	state.Prefix = types.StringValue(out.Prefix)
	state.Scopes = scopes
	state.AllowedIPs = allowedIPs
	state.AllowedReferrers = allowedReferrers
	state.IsActive = types.BoolValue(out.IsActive)
	state.CreatedAt = types.StringValue(out.CreatedAt)
	if out.ExpiresAt != nil {
		state.ExpiresAt = types.StringValue(*out.ExpiresAt)
	}
	if out.Environment != nil {
		state.Environment = types.StringValue(*out.Environment)
	}
	if out.RateLimitPerMinute != nil {
		state.RateLimitPerMinute = types.Int64Value(int64(*out.RateLimitPerMinute))
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *apiKeyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state apiKeyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	scopes, d := stringListToSlice(ctx, plan.Scopes)
	resp.Diagnostics.Append(d...)
	allowedIPs, d := stringListToSlice(ctx, plan.AllowedIPs)
	resp.Diagnostics.Append(d...)
	allowedReferrers, d := stringListToSlice(ctx, plan.AllowedReferrers)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.UpdateAPIKeyInput{}
	if !plan.Name.Equal(state.Name) {
		v := plan.Name.ValueString()
		in.Name = &v
	}
	if !plan.Scopes.Equal(state.Scopes) {
		// Always send a slice (even if empty) so the backend persists the change.
		if scopes == nil {
			scopes = []string{}
		}
		in.Scopes = scopes
	}
	if !plan.RateLimitPerMinute.Equal(state.RateLimitPerMinute) {
		if !plan.RateLimitPerMinute.IsNull() && !plan.RateLimitPerMinute.IsUnknown() {
			v := int(plan.RateLimitPerMinute.ValueInt64())
			in.RateLimitPerMinute = &v
		}
	}
	if !plan.ExpiresAt.Equal(state.ExpiresAt) {
		v := plan.ExpiresAt.ValueString()
		in.ExpiresAt = &v
	}
	if !plan.AllowedIPs.Equal(state.AllowedIPs) {
		if allowedIPs == nil {
			allowedIPs = []string{}
		}
		in.AllowedIPs = allowedIPs
	}
	if !plan.Environment.Equal(state.Environment) {
		v := plan.Environment.ValueString()
		in.Environment = &v
	}
	if !plan.AllowedReferrers.Equal(state.AllowedReferrers) {
		if allowedReferrers == nil {
			allowedReferrers = []string{}
		}
		in.AllowedReferrers = allowedReferrers
	}

	out, err := r.client.UpdateAPIKey(ctx, state.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	scopesList, d := sliceToStringList(ctx, out.Scopes)
	resp.Diagnostics.Append(d...)
	allowedIPsList, d := sliceToStringList(ctx, out.AllowedIPs)
	resp.Diagnostics.Append(d...)
	allowedReferrersList, d := sliceToStringList(ctx, out.AllowedReferrers)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	newState := state
	newState.Name = types.StringValue(out.Name)
	newState.Prefix = types.StringValue(out.Prefix)
	newState.Scopes = scopesList
	newState.AllowedIPs = allowedIPsList
	newState.AllowedReferrers = allowedReferrersList
	newState.IsActive = types.BoolValue(out.IsActive)
	newState.CreatedAt = types.StringValue(out.CreatedAt)
	if out.ExpiresAt != nil {
		newState.ExpiresAt = types.StringValue(*out.ExpiresAt)
	} else {
		newState.ExpiresAt = types.StringNull()
	}
	if out.Environment != nil {
		newState.Environment = types.StringValue(*out.Environment)
	} else {
		newState.Environment = types.StringNull()
	}
	if out.RateLimitPerMinute != nil {
		newState.RateLimitPerMinute = types.Int64Value(int64(*out.RateLimitPerMinute))
	} else {
		newState.RateLimitPerMinute = types.Int64Null()
	}
	// api_key plaintext is never re-issued — keep the value already in state.
	newState.APIKey = state.APIKey

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *apiKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state apiKeyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.RevokeAPIKey(ctx, state.ID.ValueString()); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddError("Failed to revoke API key", err.Error())
			return
		}
	}
}

func (r *apiKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

var (
	_ resource.Resource                = &apiKeyResource{}
	_ resource.ResourceWithConfigure   = &apiKeyResource{}
	_ resource.ResourceWithImportState = &apiKeyResource{}
)
