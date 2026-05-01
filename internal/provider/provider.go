// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

// Package provider implements the QuantumAPI Terraform provider built on the
// terraform-plugin-framework.
package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"github.com/quantumapi/terraform-provider-quantumapi/internal/qapi"
)

// New returns a constructor for the QuantumAPI provider, embedding the build
// version for diagnostics.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &quantumapiProvider{version: version}
	}
}

type quantumapiProvider struct {
	version string
}

// providerModel is the parsed provider {} block from HCL.
type providerModel struct {
	Endpoint types.String `tfsdk:"endpoint"`
	APIKey   types.String `tfsdk:"api_key"`
	TenantID types.String `tfsdk:"tenant_id"`
}

func (p *quantumapiProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "quantumapi"
	resp.Version = p.version
}

func (p *quantumapiProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Provider for the QuantumAPI quantum-safe identity & encryption platform (QuantumID + QuantumVault + QuantumAPI EaaS).",
		Attributes: map[string]schema.Attribute{
			"endpoint": schema.StringAttribute{
				Optional:    true,
				Description: "QuantumAPI base URL. Defaults to https://api.quantumapi.eu. Can also be set via QAPI_ENDPOINT.",
			},
			"api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "API key with the necessary scopes for the resources you intend to manage. Can also be set via QAPI_API_KEY.",
			},
			"tenant_id": schema.StringAttribute{
				Optional:    true,
				Description: "Optional tenant ID override. Useful when the API key resolves to a parent tenant. Can also be set via QAPI_TENANT_ID.",
			},
		},
	}
}

func (p *quantumapiProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data providerModel
	if diags := req.Config.Get(ctx, &data); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}

	endpoint := stringValueOrEnv(data.Endpoint, "QAPI_ENDPOINT")
	apiKey := stringValueOrEnv(data.APIKey, "QAPI_API_KEY")
	tenantID := stringValueOrEnv(data.TenantID, "QAPI_TENANT_ID")

	if apiKey == "" {
		resp.Diagnostics.AddError(
			"Missing API key",
			"The QuantumAPI provider requires an API key. Set the `api_key` attribute or the QAPI_API_KEY environment variable.",
		)
		return
	}

	client, err := qapi.NewClient(qapi.Config{
		Endpoint: endpoint,
		APIKey:   apiKey,
		TenantID: tenantID,
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to initialize QuantumAPI client", err.Error())
		return
	}

	// Hand the client off to resources/data sources via the framework's
	// dependency-injection slot.
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *quantumapiProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewKeyResource,
		NewAPIKeyResource,
		NewRotationPolicyResource,
		NewPKICAResource,
		NewPKICertificateResource,
		NewSSHCAResource,
		NewDynamicSecretConfigResource,
	}
}

func (p *quantumapiProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewKeyDataSource,
		NewPublicKeyDataSource,
	}
}

// stringValueOrEnv returns the framework-string value if known/non-null, falling
// back to the named environment variable.
func stringValueOrEnv(v types.String, envVar string) string {
	if !v.IsNull() && !v.IsUnknown() && v.ValueString() != "" {
		return v.ValueString()
	}
	return os.Getenv(envVar)
}
