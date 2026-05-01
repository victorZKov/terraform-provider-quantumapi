---
page_title: "quantumapi_pki_ca Resource - quantumapi"
subcategory: "PKI"
description: |-
  Issues a Certificate Authority (root or intermediate) inside QuantumVault PKI. Supports both classical (RSA, ECDSA) and PQC (ML-DSA-65) signing keys.
---

# quantumapi_pki_ca (Resource)

Creates a Certificate Authority inside the QuantumVault PKI engine. The
CA's private key is stored in QuantumVault and never leaves the platform —
only the certificate is exposed in state.

## Example Usage

```terraform
resource "quantumapi_pki_ca" "root" {
  name        = "Acme Root CA"
  algorithm   = "ML-DSA-65"
  common_name = "Acme Root CA"
  ttl         = "87600h" # 10 years
}
```

## Schema

### Required

- `name` (String) — Internal name for the CA. Unique within the tenant.
- `algorithm` (String) — Signing algorithm (`ML-DSA-65`, `RSA-4096`, `ECDSA-P256`, …). Forces replacement.
- `common_name` (String) — Subject CN of the CA certificate. Forces replacement.

### Optional

- `ttl` (String) — Certificate validity (Go duration). Defaults to `87600h` (10y).
- `parent_ca_id` (String) — If set, this CA is signed by another CA in the same tenant (intermediate CA). Forces replacement.
- `country`, `organization`, `organizational_unit`, `locality`, `province` (String) — DN attributes.

### Read-Only

- `id` (String) — Server-assigned identifier.
- `certificate` (String) — PEM-encoded CA certificate.
- `serial_number` (String) — Hex serial number of the CA certificate.
- `not_before`, `not_after` (String) — RFC3339 validity window.

## Note on the API path

The QuantumVault PKI route is singular — `/api/v1/pki/ca` not `/api/v1/pki/cas`.
This is invisible to provider users but documented here for those operating
the API directly.
