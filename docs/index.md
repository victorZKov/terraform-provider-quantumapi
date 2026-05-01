---
page_title: "QuantumAPI Provider"
description: |-
  Terraform provider for the QuantumAPI quantum-safe identity & encryption platform — manage post-quantum keys, secrets, applications, PKI, SSH CAs and dynamic secrets as code.
---

# QuantumAPI Provider

The QuantumAPI provider lets you declaratively manage resources on the
QuantumAPI platform — a European quantum-safe identity, encryption, and
secrets platform built on NIST PQC algorithms (ML-KEM-768, ML-DSA-65, AES-256-GCM)
running on EU-sovereign infrastructure.

This provider covers three product surfaces:

- **QuantumVault** — post-quantum key management (`quantumapi_key`,
  `quantumapi_rotation_policy`), PKI (`quantumapi_pki_ca`,
  `quantumapi_pki_certificate`), SSH CA (`quantumapi_ssh_ca`), and dynamic
  secrets (`quantumapi_dynamic_secret_config`).
- **QuantumID** — applications and OIDC client credentials (`quantumapi_api_key`).
- **QuantumAPI EaaS** — encryption-as-a-service via the same key resources.

## Example usage

```terraform
terraform {
  required_providers {
    quantumapi = {
      source  = "victorZKov/quantumapi"
      version = "~> 0.1"
    }
  }
}

provider "quantumapi" {
  endpoint = "https://api.quantumapi.eu" # default
  api_key  = var.qapi_api_key            # qapi_sk_…
}

resource "quantumapi_key" "stripe_signing" {
  name      = "stripe-webhook-signing"
  algorithm = "ML-DSA-65"
  purpose   = "signing"
}

resource "quantumapi_rotation_policy" "stripe_signing" {
  key_id            = quantumapi_key.stripe_signing.id
  rotation_interval = "30d"
}
```

## Authentication

Set `api_key` either inline (not recommended for production) or via the
`QAPI_API_KEY` environment variable. The token follows the `qapi_sk_…`
format and is the same credential used by the CLI and SDKs. Scopes on the
token determine which resources Terraform can manage — provision a
dedicated key with only the scopes you need.

## Schema

### Optional

- `endpoint` (String) — Base URL of the QuantumAPI instance. Defaults to
  `https://api.quantumapi.eu`. Override for self-hosted / on-premises
  deployments.
- `api_key` (String, Sensitive) — QuantumAPI API key (`qapi_sk_…`). Falls
  back to `QAPI_API_KEY` environment variable.
- `tenant_id` (String) — Optional tenant scope override. Falls back to
  `QAPI_TENANT_ID` environment variable.

## Source

Source for the provider is maintained in the QuantumAPI monorepo under
[`src/integrations/terraform-provider-quantumapi/`](https://github.com/victorZKov/quantumapi/tree/main/src/integrations/terraform-provider-quantumapi)
and synced to [`victorZKov/terraform-provider-quantumapi`](https://github.com/victorZKov/terraform-provider-quantumapi)
on every `terraform-provider/v*` tag. Open issues against the standalone
repo or the unified support tracker.

## License

[Apache-2.0](https://github.com/victorZKov/terraform-provider-quantumapi/blob/main/LICENSE).
