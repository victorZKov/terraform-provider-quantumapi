// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/quantumapi/terraform-provider-quantumapi/internal/qapi"
)

// NewPKICertificateResource returns a Terraform Resource for
// quantumapi_pki_certificate.
func NewPKICertificateResource() resource.Resource { return &pkiCertificateResource{} }

type pkiCertificateResource struct{ client *qapi.Client }

type pkiCertificateResourceModel struct {
	ID           types.String `tfsdk:"id"`
	CAID         types.String `tfsdk:"ca_id"`
	CommonName   types.String `tfsdk:"common_name"`
	SubjectDN    types.String `tfsdk:"subject_dn"`
	DNSNames     types.List   `tfsdk:"dns_names"`
	IPAddresses  types.List   `tfsdk:"ip_addresses"`
	KeySize      types.Int64  `tfsdk:"key_size"`
	ValidityDays types.Int64  `tfsdk:"validity_days"`

	// Computed
	SerialNumber   types.String `tfsdk:"serial_number"`
	CertificatePEM types.String `tfsdk:"certificate_pem"`
	PrivateKeyPEM  types.String `tfsdk:"private_key_pem"`
	NotBefore      types.String `tfsdk:"not_before"`
	NotAfter       types.String `tfsdk:"not_after"`
	Status         types.String `tfsdk:"status"`
	CreatedAt      types.String `tfsdk:"created_at"`
}

func (r *pkiCertificateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_pki_certificate"
}

func (r *pkiCertificateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Issues a leaf certificate from a `quantumapi_pki_ca`. " +
			"The private key is generated server-side and returned only at issuance " +
			"— save it carefully because it cannot be re-fetched.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:    true,
				Description: "Server-assigned certificate ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"ca_id": schema.StringAttribute{
				Required:    true,
				Description: "Issuing CA ID.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"common_name": schema.StringAttribute{
				Required:    true,
				Description: "Subject Common Name (CN).",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
				},
			},
			"subject_dn": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "Full Subject Distinguished Name. Defaults to `CN={common_name}` if omitted.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"dns_names": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Subject Alternative Name DNS entries.",
				PlanModifiers: []planmodifier.List{
					listRequiresReplaceLocal{},
				},
			},
			"ip_addresses": schema.ListAttribute{
				ElementType: types.StringType,
				Optional:    true,
				Description: "Subject Alternative Name IP entries.",
				PlanModifiers: []planmodifier.List{
					listRequiresReplaceLocal{},
				},
			},
			"key_size": schema.Int64Attribute{
				Optional:    true,
				Description: "RSA key size in bits. Defaults to 2048. Cannot be changed after issuance.",
				PlanModifiers: []planmodifier.Int64{
					int64RequiresReplaceLocal{},
				},
			},
			"validity_days": schema.Int64Attribute{
				Optional: true,
				Description: "Certificate lifetime in days. Defaults to 365. Capped at the issuing CA's `not_after`. " +
					"Cannot be changed after issuance.",
				PlanModifiers: []planmodifier.Int64{
					int64RequiresReplaceLocal{},
				},
			},
			"serial_number": schema.StringAttribute{
				Computed:    true,
				Description: "Hex-encoded certificate serial number.",
			},
			"certificate_pem": schema.StringAttribute{
				Computed:    true,
				Description: "PEM-encoded leaf certificate.",
			},
			"private_key_pem": schema.StringAttribute{
				Computed:    true,
				Sensitive:   true,
				Description: "PEM-encoded RSA private key. Returned only at issuance — store it securely.",
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"not_before": schema.StringAttribute{
				Computed:    true,
				Description: "Validity start (RFC3339).",
			},
			"not_after": schema.StringAttribute{
				Computed:    true,
				Description: "Validity end (RFC3339).",
			},
			"status": schema.StringAttribute{
				Computed:    true,
				Description: "Lifecycle status (e.g. `Active`, `Revoked`, `Expired`).",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "Server-side issuance timestamp (RFC3339).",
			},
		},
	}
}

func (r *pkiCertificateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *pkiCertificateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pkiCertificateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dnsNames, d := stringListToSlice(ctx, plan.DNSNames)
	resp.Diagnostics.Append(d...)
	ipAddresses, d := stringListToSlice(ctx, plan.IPAddresses)
	resp.Diagnostics.Append(d...)
	if resp.Diagnostics.HasError() {
		return
	}

	in := qapi.IssueCertificateInput{
		CAID:        plan.CAID.ValueString(),
		CommonName:  plan.CommonName.ValueString(),
		DNSNames:    dnsNames,
		IPAddresses: ipAddresses,
	}
	if !plan.SubjectDN.IsNull() && !plan.SubjectDN.IsUnknown() && plan.SubjectDN.ValueString() != "" {
		v := plan.SubjectDN.ValueString()
		in.SubjectDN = &v
	}
	if !plan.KeySize.IsNull() && !plan.KeySize.IsUnknown() {
		v := int(plan.KeySize.ValueInt64())
		in.KeySize = &v
	}
	if !plan.ValidityDays.IsNull() && !plan.ValidityDays.IsUnknown() {
		v := int(plan.ValidityDays.ValueInt64())
		in.ValidityDays = &v
	}

	out, err := r.client.IssueCertificate(ctx, in)
	if err != nil {
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	state, mapDiags := mapPKICertificateToModel(ctx, out)
	resp.Diagnostics.Append(mapDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Preserve plan-only fields the backend doesn't echo on read.
	state.KeySize = plan.KeySize
	state.ValidityDays = plan.ValidityDays

	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pkiCertificateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pkiCertificateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	out, err := r.client.GetCertificate(ctx, state.ID.ValueString())
	if err != nil {
		if qapi.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Client Error", err.Error())
		return
	}

	newState, mapDiags := mapPKICertificateToModel(ctx, out)
	resp.Diagnostics.Append(mapDiags...)
	if resp.Diagnostics.HasError() {
		return
	}
	// Preserve fields not returned on subsequent reads.
	newState.PrivateKeyPEM = state.PrivateKeyPEM
	newState.KeySize = state.KeySize
	newState.ValidityDays = state.ValidityDays

	resp.Diagnostics.Append(resp.State.Set(ctx, &newState)...)
}

func (r *pkiCertificateResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError(
		"Update not supported for quantumapi_pki_certificate",
		"All mutable fields are RequiresReplace; this should not be reachable.")
}

func (r *pkiCertificateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state pkiCertificateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.RevokeCertificate(ctx, state.ID.ValueString(), "terraform-destroy"); err != nil {
		if !qapi.IsNotFound(err) {
			resp.Diagnostics.AddWarning(
				"Certificate revocation on delete failed",
				"Could not revoke certificate on destroy. The certificate may remain valid: "+err.Error())
		}
	}
}

func (r *pkiCertificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func mapPKICertificateToModel(ctx context.Context, c *qapi.PKICertificate) (pkiCertificateResourceModel, diag.Diagnostics) {
	var diags diag.Diagnostics
	dnsList, d := sliceToStringList(ctx, c.DNSNames)
	diags.Append(d...)
	ipList, d := sliceToStringList(ctx, c.IPAddresses)
	diags.Append(d...)

	m := pkiCertificateResourceModel{
		ID:             types.StringValue(c.ID),
		CAID:           types.StringValue(c.CAID),
		SubjectDN:      types.StringValue(c.SubjectDN),
		DNSNames:       dnsList,
		IPAddresses:    ipList,
		SerialNumber:   types.StringValue(c.SerialNumber),
		CertificatePEM: types.StringValue(c.CertificatePEM),
		PrivateKeyPEM:  types.StringValue(c.PrivateKeyPEM),
		NotBefore:      types.StringValue(c.NotBefore),
		NotAfter:       types.StringValue(c.NotAfter),
		Status:         types.StringValue(c.Status),
		CreatedAt:      types.StringValue(c.CreatedAt),
	}
	if c.CommonName != nil {
		m.CommonName = types.StringValue(*c.CommonName)
	} else {
		m.CommonName = types.StringValue("")
	}
	return m, diags
}

var (
	_ resource.Resource                = &pkiCertificateResource{}
	_ resource.ResourceWithConfigure   = &pkiCertificateResource{}
	_ resource.ResourceWithImportState = &pkiCertificateResource{}
)
