// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccRotationPolicyResource_basic exercises the full lifecycle against a
// real backend. Gated on TF_ACC=1; skipped during unit-test runs.
//
//	TF_ACC=1 \
//	QAPI_API_KEY=qapi_sk_… \
//	QAPI_ENDPOINT=https://api.dev.quantumapi.eu \
//	  go test ./internal/provider/ -run '^TestAccRotationPolicyResource_basic$' -v
func TestAccRotationPolicyResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_key" "target" {
  name      = "tf-acc-rotation-target"
  algorithm = "ML-KEM-768"
  key_type  = "asymmetric-encryption"
}

resource "quantumapi_rotation_policy" "test" {
  name        = "tf-acc-daily"
  target_type = "CryptoKey"
  target_id   = quantumapi_key.target.id
  frequency   = "Daily"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_rotation_policy.test", "name", "tf-acc-daily"),
					resource.TestCheckResourceAttr("quantumapi_rotation_policy.test", "frequency", "Daily"),
					resource.TestCheckResourceAttrSet("quantumapi_rotation_policy.test", "id"),
					resource.TestCheckResourceAttrSet("quantumapi_rotation_policy.test", "next_rotation_at"),
				),
			},
		},
	})
}
