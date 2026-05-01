// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccPKICertificateResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_pki_ca" "ca" {
  name           = "tf-acc-issuing-ca"
  validity_years = 5
}

resource "quantumapi_pki_certificate" "leaf" {
  ca_id         = quantumapi_pki_ca.ca.id
  common_name   = "tf-acc-svc.example"
  dns_names     = ["tf-acc-svc.example"]
  validity_days = 30
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_pki_certificate.leaf", "common_name", "tf-acc-svc.example"),
					resource.TestCheckResourceAttr("quantumapi_pki_certificate.leaf", "status", "Active"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_certificate.leaf", "certificate_pem"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_certificate.leaf", "private_key_pem"),
					resource.TestCheckResourceAttrSet("quantumapi_pki_certificate.leaf", "serial_number"),
				),
			},
		},
	})
}
