---
page_title: "quantumapi_key Resource - quantumapi"
subcategory: "Vault"
description: |-
  Manages a cryptographic key in QuantumVault. Supports both classical and NIST PQC algorithms (ML-KEM-768, ML-DSA-65, AES-256-GCM, RSA-4096, …).
---

# quantumapi_key (Resource)

Manages a cryptographic key in QuantumVault. The same resource is used for
symmetric AES keys, asymmetric encryption (ML-KEM, RSA, EC), and
asymmetric signing (ML-DSA, ECDSA). Algorithm and key type are immutable
after creation — changing them triggers replacement.

## Example Usage

```terraform
resource "quantumapi_key" "webhook_signing" {
  name        = "stripe-webhook-signing"
  algorithm   = "ML-DSA-65"
  key_type    = "asymmetric-signing"
  description = "ML-DSA-65 for verifying Stripe webhook signatures"
}
```

## Schema

### Required

- `name` (String) — Human-readable name. Unique within the tenant.
- `algorithm` (String) — Algorithm identifier (`ML-KEM-768`, `ML-DSA-65`, `AES-256-GCM`, `RSA-4096`, `ECDSA-P256`, …). Forces replacement.
- `key_type` (String) — One of `symmetric`, `asymmetric-encryption`, `asymmetric-signing`. Forces replacement.

### Optional

- `description` (String) — Optional human-readable description.
- `is_default` (Boolean) — If true, this key becomes the tenant default for its purpose at creation time.

### Read-Only

- `id` (String) — Server-assigned unique identifier.
- `state` (String) — Lifecycle state (`active`, `disabled`, `pending_deletion`).
- `is_active` (Boolean) — Whether the key is usable for crypto operations.
- `version` (Number) — Current version (increments on rotation).
- `created_at` (String) — RFC3339 timestamp of creation.

## Import

```bash
terraform import quantumapi_key.webhook_signing key_abc123…
```
