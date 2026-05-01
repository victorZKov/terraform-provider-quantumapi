// Copyright 2026 QuantumAPI
// SPDX-License-Identifier: Apache-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDynamicSecretConfigResource_basic(t *testing.T) {
	preCheck(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "quantumapi_dynamic_secret_config" "pg" {
  name                 = "tf-acc-pg"
  backend_type         = "PostgreSql"
  connection_string    = "Host=localhost;Username=admin;Password=replaced-by-vault"
  creation_statement   = "CREATE USER \"{{name}}\" WITH PASSWORD '{{password}}';"
  revocation_statement = "DROP USER \"{{name}}\";"
  default_ttl_seconds  = 1800
  max_ttl_seconds      = 7200
  max_leases           = 25
}
`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("quantumapi_dynamic_secret_config.pg", "name", "tf-acc-pg"),
					resource.TestCheckResourceAttr("quantumapi_dynamic_secret_config.pg", "backend_type", "PostgreSql"),
					resource.TestCheckResourceAttr("quantumapi_dynamic_secret_config.pg", "max_leases", "25"),
					resource.TestCheckResourceAttrSet("quantumapi_dynamic_secret_config.pg", "id"),
				),
			},
		},
	})
}
