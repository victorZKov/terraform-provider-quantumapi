// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccPKICAResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_pki_ca" "root" {
  name           = "tf-acc-root-ca"
  organization   = "Mislata Acceptance"
  country        = "EU"
  validity_years = 5
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_pki_ca.root", "name", "tf-acc-root-ca"),
					resource.TestCheckResourceAttr("quantumapi_pki_ca.root", "is_root", "true"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_ca.root", "id"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_ca.root", "serial_number"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_ca.root", "certificate_pem"),
				),
			},
		},
	})
}
