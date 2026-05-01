---
page_title: "quantumapi_dynamic_secret_config Resource - quantumapi"
subcategory: "Vault"
description: |-
  Configures a dynamic-secret backend (database, cloud, etc.). On read, QuantumVault generates short-lived credentials with a configurable TTL and revokes them when the lease expires.
---

# quantumapi_dynamic_secret_config (Resource)

Configures a dynamic-secret backend in QuantumVault. Once configured, calls
to QuantumVault's dynamic-secrets API generate short-lived credentials on
demand. QuantumVault tracks leases and revokes credentials automatically
once the TTL expires (handled by the `LeaseExpirationJob` background worker).

## Example Usage

```terraform
resource "quantumapi_dynamic_secret_config" "postgres_app" {
  name             = "postgres-app-readonly"
  backend          = "postgresql"
  default_ttl      = "1h"
  max_ttl          = "24h"

  config = {
    connection_url = "postgresql://qapi-admin@db.internal:5432/postgres"
    username       = var.pg_admin_user
    password       = var.pg_admin_password
    role_creation_statement = <<-SQL
      CREATE ROLE "{{name}}" WITH LOGIN PASSWORD '{{password}}'
        VALID UNTIL '{{expiration}}' INHERIT;
      GRANT SELECT ON ALL TABLES IN SCHEMA public TO "{{name}}";
    SQL
  }
}
```

## Schema

### Required

- `name` (String) — Internal name of the dynamic-secret config. Forces replacement.
- `backend` (String) — Backend type (`postgresql`, `mysql`, `mongodb`, `aws-iam`, `azure-sp`, …).
- `config` (Map of String) — Backend-specific configuration. Sensitive values are masked.

### Optional

- `default_ttl` (String) — Default lease duration when the consumer doesn't request a specific TTL. Defaults to `1h`.
- `max_ttl` (String) — Maximum allowed lease duration. Defaults to `24h`.

### Read-Only

- `id` (String) — Server-assigned identifier.
- `created_at` (String) — RFC3339 timestamp.
