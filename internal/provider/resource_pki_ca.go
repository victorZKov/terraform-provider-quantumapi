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

// NewPKICAResource returns a Terraform Resource for quantumapi_pki_ca.
func NewPKICAResource() resource.Resource { return &pkiCAResource{} }

type pkiCAResource struct{ client *qapi.Client }

type pkiCAResourceModel struct {
	ID            types.String `tfsdk:"id"`
	Name          types.String `tfsdk:"name"`
	SubjectDN     types.String `tfsdk:"subject_dn"`
	Organization  types.String `tfsdk:"organization"`
	Country       types.String `tfsdk:"country"`
	ParentCAID    types.String `tfsdk:"parent_ca_id"`
	KeySize       types.Int64  `tfsdk:"key_size"`
	ValidityYears types.Int64  `tfsdk:"validity_years"`

	// Computed
	SerialNumber   types.String `tfsdk:"serial_number"`
	IsRoot         types.Bool   `tfsdk:"is_root"`
	NotBefore      types.String `tfsdk:"not_before"`
	NotAfter       types.String `tfsdk:"not_after"`
	IsEnabled      types.Bool   `tfsdk:"is_enabled"`
	IsExpired      types.Bool   `tfsdk:"is_expired"`
	CertificatePEM types.String `tfsdk:"certificate_pem"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func (r *pkiCAResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pki_ca"
}

func (r *pkiCAResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages an internal-PKI Certificate Authority (root or intermediate). " +
			"The backend generates the RSA key pair and stores the private key encrypted at rest.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Server-assigned CA ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"name": schema.StringAttribute{
				Required:    true,
				Description: "Human-readable CA name. Unique within the tenant.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subject_dn": schema.StringAttribute{
				Optional: true,
				Computed: true,
				Description: "Subject Distinguished Name embedded in the CA certificate. " +
					"Defaults to `CN={name},O={organization},C={country}`.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"organization": schema.StringAttribute{
				Optional:    true,
				Description: "Organization (`O=`) component used when `subject_dn` is not set.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"country": schema.StringAttribute{
				Optional:    true,
				Description: "Country (`C=`) component used when `subject_dn` is not set.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"parent_ca_id": schema.StringAttribute{
				Optional:    true,
				Description: "Parent CA ID. Required for intermediate CAs; omit for root.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"key_size": schema.Int64Attribute{
				Optional:    true,
				Description: "RSA key size in bits. Defaults to 4096. Cannot be changed after creation.",
				PlanModifiers: []planmodifier.Int64{
					int64RequiresReplaceLocal{},
				},
			},
			"validity_years": schema.Int64Attribute{
				Optional: true,
				Description: "CA lifetime in years. Defaults to 10 for root, 5 for intermediates. " +
					"Cannot be changed after creation.",
				PlanModifiers: []planmodifier.Int64{
					int64RequiresReplaceLocal{},
				},
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "Hex-encoded CA certificate serial number.",
			},
			"is_root": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether this is a self-signed root CA.",
			},
			"not_before": schema.StringAttribute{
				Computed:    true,
				Description: "Validity start (RFC3339).",
			},
			"not_after": schema.StringAttribute{
				Computed:    true,
				Description: "Validity end (RFC3339).",
			},
			"is_enabled": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the CA is currently enabled. Disabled CAs reject `pki_certificate` issuance.",
			},
			"is_expired": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether the CA certificate is past its `not_after`.",
			},
			"certificate_pem": schema.StringAttribute{
				Computed:    true,
				Description: "PEM-encoded CA certificate.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side creation timestamp (RFC3339).",
			},
		},
	}
}

func (r *pkiCAResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *pkiCAResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pkiCAResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.CreatePKICAInput{Name: plan.Name.ValueString()}
	if !plan.SubjectDN.IsNull() && !plan.SubjectDN.IsUnknown() && plan.SubjectDN.ValueString() != "" {
		v := plan.SubjectDN.ValueString()
		in.SubjectDN = &v
	}
	if !plan.Organization.IsNull() && !plan.Organization.IsUnknown() {
		v := plan.Organization.ValueString()
		in.Organization = &v
	}
	if !plan.Country.IsNull() && !plan.Country.IsUnknown() {
		v := plan.Country.ValueString()
		in.Country = &v
	}
	if !plan.ParentCAID.IsNull() && !plan.ParentCAID.IsUnknown() && plan.ParentCAID.ValueString() != "" {
		v := plan.ParentCAID.ValueString()
		in.ParentCAID = &v
	}
	if !plan.KeySize.IsNull() && !plan.KeySize.IsUnknown() {
		v := int(plan.KeySize.ValueInt64())
		in.KeySize = &v
	}
	if !plan.ValidityYears.IsNull() && !plan.ValidityYears.IsUnknown() {
		v := int(plan.ValidityYears.ValueInt64())
		in.ValidityYears = &v
	}

	out, err := r.client.CreatePKICA(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	// Fetch the PEM-encoded certificate from the dedicated endpoint.
	pem, err := r.client.GetPKICACertificatePEM(ctx, out.ID)
	if err != nil {
		// Non-fatal: CA was created, leave certificate_pem empty so the next
		// Read() picks it up.
		pem = ""
	}

	state := mapPKICAToModel(out, pem)
	// Preserve user-supplied fields the backend doesn't echo back.
	state.Organization = plan.Organization
	state.Country = plan.Country
	state.KeySize = plan.KeySize
	state.ValidityYears = plan.ValidityYears

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pkiCAResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pkiCAResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetPKICA(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	pem, err := r.client.GetPKICACertificatePEM(ctx, out.ID)
	if err != nil {
		// Don't fail the read on a transient PEM fetch error — keep prior state.
		pem = state.CertificatePEM.ValueString()
	}

	newState := mapPKICAToModel(out, pem)
	// Preserve user-supplied fields the backend doesn't echo.
	newState.Organization = state.Organization
	newState.Country = state.Country
	newState.KeySize = state.KeySize
	newState.ValidityYears = state.ValidityYears

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *pkiCAResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	// All non-computed fields are RequiresReplace, so Update should never be
	// called by Terraform. Guard with an explicit error anyway.
	resp.Diagnostics.AddError(
		"Update not supported for quantumapi_pki_ca",
		"All mutable fields are marked RequiresReplace; this should not be reachable.")
}

func (r *pkiCAResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pkiCAResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Backend has no DELETE endpoint for CAs — disable instead. The resource
	// will be removed from state regardless.
	if _, err := r.client.DisablePKICA(ctx, state.ID.ValueString()); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddWarning(
				"CA disable on delete failed",
				"Could not disable CA on destroy. The CA may remain enabled in the platform: "+err.Error())
		}
	}
}

func (r *pkiCAResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func mapPKICAToModel(c *qapi.PKICA, pem string) pkiCAResourceModel {
	m := pkiCAResourceModel{
		ID:             types.StringValue(c.ID),
		Name:           types.StringValue(c.Name),
		SubjectDN:      types.StringValue(c.SubjectDN),
		SerialNumber:   types.StringValue(c.SerialNumber),
		IsRoot:         types.BoolValue(c.IsRoot),
		NotBefore:      types.StringValue(c.NotBefore),
		NotAfter:       types.StringValue(c.NotAfter),
		IsEnabled:      types.BoolValue(c.IsEnabled),
		IsExpired:      types.BoolValue(c.IsExpired),
		CertificatePEM: types.StringValue(pem),
		CreatedAt:      types.StringValue(c.CreatedAt),
	}
	if c.ParentCAID != nil {
		m.ParentCAID = types.StringValue(*c.ParentCAID)
	} else {
		m.ParentCAID = types.StringNull()
	}
	return m
}

var (
	_ resource.Resource                = &pkiCAResource{}
	_ resource.ResourceWithConfigure   = &pkiCAResource{}
	_ resource.ResourceWithImportState = &pkiCAResource{}
)
