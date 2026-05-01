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

// NewDynamicSecretConfigResource returns a Terraform Resource for
// quantumapi_dynamic_secret_config.
func NewDynamicSecretConfigResource() resource.Resource { return &dynamicSecretConfigResource{} }

type dynamicSecretConfigResource struct{ client *qapi.Client }

type dynamicSecretConfigResourceModel struct {
	ID                  types.String `tfsdk:"id"`
	Name                types.String `tfsdk:"name"`
	BackendType         types.String `tfsdk:"backend_type"`
	ConnectionString    types.String `tfsdk:"connection_string"`
	CreationStatement   types.String `tfsdk:"creation_statement"`
	RevocationStatement types.String `tfsdk:"revocation_statement"`
	DefaultTTLSeconds   types.Int64  `tfsdk:"default_ttl_seconds"`
	MaxTTLSeconds       types.Int64  `tfsdk:"max_ttl_seconds"`
	MaxLeases           types.Int64  `tfsdk:"max_leases"`

	// Computed
	IsEnabled types.Bool   `tfsdk:"is_enabled"`
	CreatedAt types.String `tfsdk:"created_at"`
}

func (r *dynamicSecretConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dynamic_secret_config"
}

func (r *dynamicSecretConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Configures a dynamic secret backend (PostgreSQL, MySQL, MongoDB, RabbitMQ, …). " +
			"Once configured, callers issue short-lived credentials via the platform's lease APIs.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Server-assigned config ID.",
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
			"backend_type": schema.StringAttribute{
				Required: true,
				Description: "Backend identifier accepted by the platform: " +
					"`PostgreSql`, `MySql`, `MongoDb`, `RabbitMq`, or `Custom`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"connection_string": schema.StringAttribute{
				Required:    true,
				Sensitive:   true,
				Description: "Connection string used by the platform to provision and revoke leases. Stored encrypted.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"creation_statement": schema.StringAttribute{
				Required:    true,
				Description: "Backend-native statement that creates a temporary user. Use `{{name}}`/`{{password}}` placeholders.",
			},
			"revocation_statement": schema.StringAttribute{
				Required:    true,
				Description: "Backend-native statement that revokes a temporary user.",
			},
			"default_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Default lease TTL in seconds. Defaults to 3600 (1h).",
			},
			"max_ttl_seconds": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum lease TTL in seconds. Defaults to 86400 (24h).",
			},
			"max_leases": schema.Int64Attribute{
				Optional:    true,
				Computed:    true,
				Description: "Maximum number of concurrent active leases. Defaults to 100.",
			},
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the config is currently enabled (lease issuance is rejected when disabled).",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
		},
	}
}

func (r *dynamicSecretConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dynamicSecretConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dynamicSecretConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreateDynamicSecretConfigInput{
		Name:                plan.Name.ValueString(),
		BackendType:         plan.BackendType.ValueString(),
		ConnectionString:    plan.ConnectionString.ValueString(),
		CreationStatement:   plan.CreationStatement.ValueString(),
		RevocationStatement: plan.RevocationStatement.ValueString(),
	}
	if !plan.DefaultTTLSeconds.IsNull() && !plan.DefaultTTLSeconds.IsUnknown() {
		v := int(plan.DefaultTTLSeconds.ValueInt64())
		in.DefaultTTLSeconds = &v
	}
	if !plan.MaxTTLSeconds.IsNull() && !plan.MaxTTLSeconds.IsUnknown() {
		v := int(plan.MaxTTLSeconds.ValueInt64())
		in.MaxTTLSeconds = &v
	}
	if !plan.MaxLeases.IsNull() && !plan.MaxLeases.IsUnknown() {
		v := int(plan.MaxLeases.ValueInt64())
		in.MaxLeases = &v
	}

	out, err := r.client.CreateDynamicSecretConfig(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	state := mapDynamicSecretConfigToModel(out)
	// Preserve sensitive/secret inputs the backend doesn't echo.
	state.ConnectionString = plan.ConnectionString
	state.CreationStatement = plan.CreationStatement
	state.RevocationStatement = plan.RevocationStatement

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dynamicSecretConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dynamicSecretConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetDynamicSecretConfig(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	newState := mapDynamicSecretConfigToModel(out)
	// Preserve fields the backend doesn't echo on read.
	newState.ConnectionString = state.ConnectionString
	newState.CreationStatement = state.CreationStatement
	newState.RevocationStatement = state.RevocationStatement

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *dynamicSecretConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dynamicSecretConfigResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.UpdateDynamicSecretConfigInput{}
	if !plan.DefaultTTLSeconds.IsNull() && !plan.DefaultTTLSeconds.IsUnknown() {
		v := int(plan.DefaultTTLSeconds.ValueInt64())
		in.DefaultTTLSeconds = &v
	}
	if !plan.MaxTTLSeconds.IsNull() && !plan.MaxTTLSeconds.IsUnknown() {
		v := int(plan.MaxTTLSeconds.ValueInt64())
		in.MaxTTLSeconds = &v
	}
	if !plan.MaxLeases.IsNull() && !plan.MaxLeases.IsUnknown() {
		v := int(plan.MaxLeases.ValueInt64())
		in.MaxLeases = &v
	}
	if !plan.CreationStatement.Equal(state.CreationStatement) {
		v := plan.CreationStatement.ValueString()
		in.CreationStatement = &v
	}
	if !plan.RevocationStatement.Equal(state.RevocationStatement) {
		v := plan.RevocationStatement.ValueString()
		in.RevocationStatement = &v
	}

	out, err := r.client.UpdateDynamicSecretConfig(ctx, state.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	newState := mapDynamicSecretConfigToModel(out)
	newState.ConnectionString = plan.ConnectionString
	newState.CreationStatement = plan.CreationStatement
	newState.RevocationStatement = plan.RevocationStatement

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *dynamicSecretConfigResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dynamicSecretConfigResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteDynamicSecretConfig(ctx, state.ID.ValueString()); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddError("Client Error", err.Error())
			return
		}
	}
}

func (r *dynamicSecretConfigResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func mapDynamicSecretConfigToModel(c *qapi.DynamicSecretConfig) dynamicSecretConfigResourceModel {
	return dynamicSecretConfigResourceModel{
		ID:                types.StringValue(c.ID),
		Name:              types.StringValue(c.Name),
		BackendType:       types.StringValue(c.BackendType),
		DefaultTTLSeconds: types.Int64Value(int64(c.DefaultTTLSeconds)),
		MaxTTLSeconds:     types.Int64Value(int64(c.MaxTTLSeconds)),
		MaxLeases:         types.Int64Value(int64(c.MaxLeases)),
		IsEnabled:         types.BoolValue(c.IsEnabled),
		CreatedAt:         types.StringValue(c.CreatedAt),
	}
}

var (
	_ resource.Resource                = &dynamicSecretConfigResource{}
	_ resource.ResourceWithConfigure   = &dynamicSecretConfigResource{}
	_ resource.ResourceWithImportState = &dynamicSecretConfigResource{}
)
