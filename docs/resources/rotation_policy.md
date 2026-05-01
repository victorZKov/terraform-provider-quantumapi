---
page_title: "quantumapi_rotation_policy Resource - quantumapi"
subcategory: "Vault"
description: |-
  Configures automatic rotation for a key — interval, grace period, and trigger source.
---

# quantumapi_rotation_policy (Resource)

Attaches an automatic rotation policy to a `quantumapi_key`. When the
interval elapses, QuantumVault rotates the key in place, preserving the
key id and rolling over its version. Older versions remain available for
the configured grace period to support in-flight ciphertexts.

## Example Usage

```terraform
resource "quantumapi_key" "stripe" {
  name      = "stripe-webhook-signing"
  algorithm = "ML-DSA-65"
  key_type  = "asymmetric-signing"
}

resource "quantumapi_rotation_policy" "stripe" {
  key_id            = quantumapi_key.stripe.id
  rotation_interval = "30d"
  grace_period      = "7d"
}
```

## Schema

### Required

- `key_id` (String) — Id of the key this policy applies to. Forces replacement on change.
- `rotation_interval` (String) — Go duration string (`30d`, `90d`, `6m`). Time between automatic rotations.

### Optional

- `grace_period` (String) — Duration old key versions remain decryptable after rotation. Defaults to `7d`.
- `enabled` (Boolean) — Whether the policy is active. Defaults to `true`.

### Read-Only

- `id` (String) — Policy identifier.
- `next_rotation_at` (String) — RFC3339 timestamp of the next scheduled rotation.
- `last_rotated_at` (String) — RFC3339 timestamp of the most recent rotation, if any.
