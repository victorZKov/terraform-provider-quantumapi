---
page_title: "quantumapi_api_key Resource - quantumapi"
subcategory: "Identity"
description: |-
  Manages an API key on QuantumID. Provisions a scoped credential that pipelines, services, or the QuantumAPI CLI/SDKs use to call the platform.
---

# quantumapi_api_key (Resource)

Provisions an API key (`qapi_sk_…`) on QuantumID with a defined set of
scopes and an optional expiration. The plaintext token is exposed once
in the Terraform state — store the state with the same care as the
secret material itself, and ideally use an encrypted backend.

## Example Usage

```terraform
resource "quantumapi_api_key" "ci_deploy" {
  name        = "ci-deploy"
  description = "Used by the CI/CD pipeline to fetch deploy-time secrets"
  scopes      = ["secrets:read", "applications:read"]
  expires_at  = "2027-05-01T00:00:00Z"
}

output "ci_deploy_token" {
  value     = quantumapi_api_key.ci_deploy.token
  sensitive = true
}
```

## Schema

### Required

- `name` (String) — Human-readable identifier for the API key.
- `scopes` (List of String) — Scopes attached to the key. Common values: `secrets:read`, `secrets:write`, `keys:read`, `keys:write`, `applications:read`, `applications:write`, `endusers:read`, `endusers:write`, `roles:read`, `roles:write`.

### Optional

- `description` (String) — Optional human-readable description.
- `expires_at` (String) — RFC3339 timestamp at which the key auto-expires. Omit for non-expiring keys.
- `application_id` (String) — Optional QuantumID application this key is bound to.

### Read-Only

- `id` (String) — Server-assigned unique identifier.
- `token` (String, Sensitive) — The plaintext `qapi_sk_…` token. Only available at creation time.
- `prefix` (String) — Non-sensitive prefix of the token (e.g. `qapi_sk_abcd`) for audit/UI display.
- `created_at` (String) — RFC3339 timestamp of creation.

## Import

API key tokens are not retrievable post-creation, so import only restores
the metadata (id, scopes, expiration) — not the secret value.

```bash
terraform import quantumapi_api_key.ci_deploy apikey_abc123…
```
