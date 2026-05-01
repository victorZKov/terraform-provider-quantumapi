---
page_title: "quantumapi_public_key Data Source - quantumapi"
subcategory: "Vault"
description: |-
  Returns the public key bytes for an asymmetric quantumapi_key, in PEM and SPKI-DER form.
---

# quantumapi_public_key (Data Source)

Returns the public key bytes for an asymmetric `quantumapi_key`. Use this
to publish a verifying key (e.g. webhook signature verification, JWKS
endpoint) without exposing the private key. Symmetric keys do not have a
public component — passing one returns an error.

## Example Usage

```terraform
data "quantumapi_public_key" "stripe_signing" {
  key_id = quantumapi_key.stripe_signing.id
}

resource "local_file" "stripe_pubkey" {
  filename = "${path.module}/stripe-signing.pub.pem"
  content  = data.quantumapi_public_key.stripe_signing.pem
}
```

## Schema

### Required

- `key_id` (String) — Id of the asymmetric key.

### Read-Only

- `pem` (String) — PEM-encoded SubjectPublicKeyInfo.
- `der_b64` (String) — Base64-encoded SPKI DER bytes (raw, no PEM wrapping).
- `algorithm` (String) — Algorithm of the underlying key.
