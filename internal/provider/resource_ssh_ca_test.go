// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSSHCAResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_ssh_ca" "test" {
  name                = "tf-acc-ssh-ca"
  key_type            = "ed25519"
  default_ttl_seconds = 3600
  max_ttl_seconds     = 7200
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_ssh_ca.test", "name", "tf-acc-ssh-ca"),
					resource.TestCheckResourceAttr("quantumapi_ssh_ca.test", "default_ttl_seconds", "3600"),
					resource.TestCheckResourceAttrSet("quantumapi_ssh_ca.test", "id"),
					resource.TestCheckResourceAttrSet("quantumapi_ssh_ca.test", "public_key"),
				),
			},
			{
				Config: `
resource "quantumapi_ssh_ca" "test" {
  name                = "tf-acc-ssh-ca"
  key_type            = "ed25519"
  default_ttl_seconds = 1800
  max_ttl_seconds     = 7200
}
`,
				Check: resource.TestCheckResourceAttr(
					"quantumapi_ssh_ca.test", "default_ttl_seconds", "1800"),
			},
		},
	})
}
