// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"context"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

// testProtoV6ProviderFactories is consumed by acceptance tests (TF_ACC=1).
var testProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"quantumapi": providerserver.NewProtocol6WithError(New("test")()),
}

// TestStringValueOrEnv verifies the env-var fallback for provider attributes.
func TestStringValueOrEnv(t *testing.T) {
	t.Setenv("TEST_QAPI_VAR", "from-env")

	cases := []struct {
		name     string
		input    types.String
		envVar   string
		expected string
	}{
		{"explicit-string-wins", types.StringValue("explicit"), "TEST_QAPI_VAR", "explicit"},
		{"null-falls-back-to-env", types.StringNull(), "TEST_QAPI_VAR", "from-env"},
		{"unknown-falls-back-to-env", types.StringUnknown(), "TEST_QAPI_VAR", "from-env"},
		{"empty-falls-back-to-env", types.StringValue(""), "TEST_QAPI_VAR", "from-env"},
		{"unset-env-returns-empty", types.StringNull(), "TEST_QAPI_VAR_UNSET", ""},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			got := stringValueOrEnv(tc.input, tc.envVar)
			if got != tc.expected {
				t.Errorf("stringValueOrEnv(%v, %s) = %q; want %q", tc.input, tc.envVar, got, tc.expected)
			}
		})
	}
}

// TestProvider_RegistersResourcesAndDataSources is a smoke test ensuring all
// resources and data sources can be instantiated without panicking. Acceptance
// tests are gated on TF_ACC=1 because they hit a real backend.
func TestProvider_RegistersResourcesAndDataSources(t *testing.T) {
	p := New("test")()
	ctx := context.Background()

	resources := p.Resources(ctx)
	if got := len(resources); got != 7 {
		t.Errorf("expected 7 resources, got %d", got)
	}
	for i, factory := range resources {
		if factory == nil {
			t.Errorf("resource factory #%d is nil", i)
			continue
		}
		if r := factory(); r == nil {
			t.Errorf("resource factory #%d returned nil", i)
		}
	}

	dataSources := p.DataSources(ctx)
	if got := len(dataSources); got != 2 {
		t.Errorf("expected 2 data sources, got %d", got)
	}
}

// preCheck is invoked by every acceptance test. It enforces the env-var gate
// described in the README so unit-test runs (TF_ACC unset) skip them.
func preCheck(t *testing.T) {
	if os.Getenv("TF_ACC") == "" {
		t.Skip("TF_ACC not set — skipping acceptance test")
	}
	if os.Getenv("QAPI_API_KEY") == "" {
		t.Skip("QAPI_API_KEY not set — skipping acceptance test")
	}
}
