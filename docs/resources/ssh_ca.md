---
page_title: "quantumapi_ssh_ca Resource - quantumapi"
subcategory: "PKI"
description: |-
  Provisions an SSH Certificate Authority that signs ephemeral SSH user / host certificates.
---

# quantumapi_ssh_ca (Resource)

Provisions an SSH Certificate Authority. The CA's private key never leaves
QuantumVault — it is used internally to sign ephemeral SSH user and host
certificates. The public key is exposed and is what you install in your
target hosts' `TrustedUserCAKeys` / `HostCertificate`.

## Example Usage

```terraform
resource "quantumapi_ssh_ca" "users" {
  name      = "Acme SSH user CA"
  algorithm = "ECDSA-P256" # ed25519 is substituted with ecdsa-p256 server-side
}

output "users_ca_public_key" {
  value = quantumapi_ssh_ca.users.public_key
}
```

## Schema

### Required

- `name` (String) — Internal name for the CA. Unique within the tenant.

### Optional

- `algorithm` (String) — Signing algorithm. Defaults to `ECDSA-P256`. **Note:** if you specify `ed25519`, QuantumVault transparently substitutes it with `ECDSA-P256` for compatibility with older OpenSSH versions on RHEL 8 and Ubuntu 20.04. This substitution is documented here because it is observable in the resulting public key.

### Read-Only

- `id` (String) — Server-assigned identifier.
- `public_key` (String) — OpenSSH public key — install in `~/.ssh/authorized_keys` (with `cert-authority` prefix) or in `TrustedUserCAKeys` on hosts.

## Note on the API path

The QuantumVault SSH CA route is singular — `/api/v1/ssh/ca` not
`/api/v1/ssh/cas`. Visible if you operate the API directly.
