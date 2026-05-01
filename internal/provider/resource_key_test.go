// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Acceptance test — exercised only when TF_ACC=1 and the platform is reachable.
//
//	TF_ACC=1 \
//	QAPI_API_KEY=qapi_sk_… \
//	QAPI_ENDPOINT=https://api.dev.quantumapi.eu \
//	  go test ./internal/provider/ -run '^TestAccKeyResource_basic$' -v
func TestAccKeyResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_key" "test" {
  name      = "tf-acc-test-key"
  algorithm = "ML-KEM-768"
  key_type  = "asymmetric-encryption"
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_key.test", "name", "tf-acc-test-key"),
					resource.TestCheckResourceAttr("quantumapi_key.test", "algorithm", "ML-KEM-768"),
					resource.TestCheckResourceAttrSet("quantumapi_key.test", "id"),
					resource.TestCheckResourceAttrSet("quantumapi_key.test", "created_at"),
				),
			},
		},
	})
}
