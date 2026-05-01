---
page_title: "quantumapi_key Data Source - quantumapi"
subcategory: "Vault"
description: |-
  Looks up an existing key by id or name and exposes its metadata (no key material).
---

# quantumapi_key (Data Source)

Looks up an existing key by id or by name. Returns the same attributes as
the `quantumapi_key` resource — except no private/symmetric key material.
For asymmetric keys, use `quantumapi_public_key` instead to also surface
the public key bytes.

## Example Usage

```terraform
data "quantumapi_key" "existing_signing" {
  name = "stripe-webhook-signing"
}

output "key_state" {
  value = data.quantumapi_key.existing_signing.state
}
```

## Schema

Either `id` or `name` is required.

### Optional

- `id` (String) — Lookup by server-assigned id.
- `name` (String) — Lookup by human-readable name.

### Read-Only

- `algorithm` (String)
- `key_type` (String)
- `description` (String)
- `state` (String)
- `is_active` (Boolean)
- `version` (Number)
- `created_at` (String)
