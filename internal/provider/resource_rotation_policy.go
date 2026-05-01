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

// NewRotationPolicyResource returns a Terraform Resource for
// quantumapi_rotation_policy.
func NewRotationPolicyResource() resource.Resource { return &rotationPolicyResource{} }

type rotationPolicyResource struct{ client *qapi.Client }

type rotationPolicyResourceModel struct {
	ID               types.String `tfsdk:"id"`
	Name             types.String `tfsdk:"name"`
	TargetType       types.String `tfsdk:"target_type"`
	TargetID         types.String `tfsdk:"target_id"`
	Frequency        types.String `tfsdk:"frequency"`
	WebhookURL       types.String `tfsdk:"webhook_url"`
	NotifyOnRotation types.Bool   `tfsdk:"notify_on_rotation"`
	IsEnabled        types.Bool   `tfsdk:"is_enabled"`

	// Computed
	LastRotatedAt  types.String `tfsdk:"last_rotated_at"`
	NextRotationAt types.String `tfsdk:"next_rotation_at"`
	RotationCount  types.Int64  `tfsdk:"rotation_count"`
	LastError      types.String `tfsdk:"last_error"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func (r *rotationPolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rotation_policy"
}

func (r *rotationPolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages a scheduled rotation policy for a key or secret. " +
			"The Hangfire worker performs rotations at the configured cadence.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Server-assigned policy ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable name for the policy.",
			},
			"target_type": schema.StringAttribute{
				Required:    true,
				Description: "Resource the policy rotates: `CryptoKey` or `Secret`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"target_id": schema.StringAttribute{
				Required:    true,
				Description: "ID of the key or secret to rotate.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"frequency": schema.StringAttribute{
				Required:    true,
				Description: "Cadence: `Daily`, `Weekly`, `Monthly`, `Quarterly`, or `Yearly`.",
			},
			"webhook_url": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Optional webhook URL invoked after each successful rotation.",
			},
			"notify_on_rotation": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Send a notification (email/webhook) on each rotation. Defaults to true.",
			},
			"is_enabled": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Whether the policy is active. Disabled policies are skipped by the worker.",
			},
			"last_rotated_at": schema.StringAttribute{
				Computed:    true,
				Description: "Timestamp of the last successful rotation (RFC3339).",
			},
			"next_rotation_at": schema.StringAttribute{
				Computed:    true,
				Description: "Scheduled timestamp of the next rotation (RFC3339).",
			},
			"rotation_count": schema.Int64Attribute{
				Computed:    true,
				Description: "Total number of rotations performed since the policy was created.",
			},
			"last_error": schema.StringAttribute{
				Computed:    true,
				Description: "Most recent rotation error, if any.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
		},
	}
}

func (r *rotationPolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *rotationPolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan rotationPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreateRotationPolicyInput{
		Name:       plan.Name.ValueString(),
		TargetType: plan.TargetType.ValueString(),
		TargetID:   plan.TargetID.ValueString(),
		Frequency:  plan.Frequency.ValueString(),
	}
	if !plan.WebhookURL.IsNull() && !plan.WebhookURL.IsUnknown() {
		v := plan.WebhookURL.ValueString()
		in.WebhookURL = &v
	}
	if !plan.NotifyOnRotation.IsNull() && !plan.NotifyOnRotation.IsUnknown() {
		v := plan.NotifyOnRotation.ValueBool()
		in.NotifyOnRotation = &v
	}

	out, err := r.client.CreateRotationPolicy(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	// If the user specified is_enabled=false on create, the backend defaults to
	// enabled — issue a follow-up update to honor the configured state.
	if !plan.IsEnabled.IsNull() && !plan.IsEnabled.IsUnknown() && !plan.IsEnabled.ValueBool() && out.IsEnabled {
		isEnabled := false
		updated, err := r.client.UpdateRotationPolicy(ctx, out.ID, qapi.UpdateRotationPolicyInput{IsEnabled: &isEnabled})
		if err != nil {
			resp.Diagnostics.AddError("Client Error", "policy created but disable follow-up failed: "+err.Error())
			return
		}
		out = updated
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapRotationPolicyToModel(out))...)
}

func (r *rotationPolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state rotationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetRotationPolicy(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapRotationPolicyToModel(out))...)
}

func (r *rotationPolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state rotationPolicyResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := plan.Name.ValueString()
	freq := plan.Frequency.ValueString()
	in := qapi.UpdateRotationPolicyInput{
		Name:      &name,
		Frequency: &freq,
	}
	if !plan.WebhookURL.IsNull() && !plan.WebhookURL.IsUnknown() {
		v := plan.WebhookURL.ValueString()
		in.WebhookURL = &v
	}
	if !plan.NotifyOnRotation.IsNull() && !plan.NotifyOnRotation.IsUnknown() {
		v := plan.NotifyOnRotation.ValueBool()
		in.NotifyOnRotation = &v
	}
	if !plan.IsEnabled.IsNull() && !plan.IsEnabled.IsUnknown() {
		v := plan.IsEnabled.ValueBool()
		in.IsEnabled = &v
	}

	out, err := r.client.UpdateRotationPolicy(ctx, state.ID.ValueString(), in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, mapRotationPolicyToModel(out))...)
}

func (r *rotationPolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state rotationPolicyResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteRotationPolicy(ctx, state.ID.ValueString()); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddError("Client Error", err.Error())
			return
		}
	}
}

func (r *rotationPolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func mapRotationPolicyToModel(p *qapi.RotationPolicy) rotationPolicyResourceModel {
	m := rotationPolicyResourceModel{
		ID:               types.StringValue(p.ID),
		Name:             types.StringValue(p.Name),
		TargetType:       types.StringValue(p.TargetType),
		TargetID:         types.StringValue(p.TargetID),
		Frequency:        types.StringValue(p.Frequency),
		NotifyOnRotation: types.BoolValue(p.NotifyOnRotation),
		IsEnabled:        types.BoolValue(p.IsEnabled),
		RotationCount:    types.Int64Value(int64(p.RotationCount)),
		CreatedAt:        types.StringValue(p.CreatedAt),
	}
	if p.WebhookURL != nil {
		m.WebhookURL = types.StringValue(*p.WebhookURL)
	} else {
		m.WebhookURL = types.StringValue("")
	}
	if p.LastRotatedAt != nil {
		m.LastRotatedAt = types.StringValue(*p.LastRotatedAt)
	} else {
		m.LastRotatedAt = types.StringValue("")
	}
	if p.NextRotationAt != nil {
		m.NextRotationAt = types.StringValue(*p.NextRotationAt)
	} else {
		m.NextRotationAt = types.StringValue("")
	}
	if p.LastError != nil {
		m.LastError = types.StringValue(*p.LastError)
	} else {
		m.LastError = types.StringValue("")
	}
	return m
}

var (
	_ resource.Resource                = &rotationPolicyResource{}
	_ resource.ResourceWithConfigure   = &rotationPolicyResource{}
	_ resource.ResourceWithImportState = &rotationPolicyResource{}
)
