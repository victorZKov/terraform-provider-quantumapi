<!-- This repo is synced automatically from
     https://github.com/victorZKov/quantumapi/tree/main/src/integrations/terraform-provider-quantumapi
     Do not edit files here directly — open a PR against the monorepo. -->

# terraform-provider-quantumapi

Terraform provider for the [QuantumAPI](https://quantumapi.eu) quantum-safe
identity and encryption platform — built on the modern
[`terraform-plugin-framework`](https://github.com/hashicorp/terraform-plugin-framework).

> **Source of truth:** this provider is developed in the QuantumAPI monorepo
> under [`src/integrations/terraform-provider-quantumapi/`](https://github.com/victorZKov/quantumapi/tree/main/src/integrations/terraform-provider-quantumapi)
> and synced to [`victorZKov/terraform-provider-quantumapi`](https://github.com/victorZKov/terraform-provider-quantumapi)
> on every `terraform-provider/v*` tag. The Terraform Registry pulls
> releases from the standalone repo.

## Status

| Component                                | Status      |
| ---------------------------------------- | ----------- |
| `quantumapi_key` resource                | implemented |
| `quantumapi_api_key` resource            | implemented (CRUD incl. PATCH) |
| `quantumapi_rotation_policy` resource    | implemented |
| `quantumapi_pki_ca` resource             | implemented |
| `quantumapi_pki_certificate` resource    | implemented |
| `quantumapi_ssh_ca` resource             | implemented |
| `quantumapi_dynamic_secret_config` res   | implemented |
| `quantumapi_key` data source             | implemented |
| `quantumapi_public_key` data source      | implemented |

## Quick start

```hcl
terraform {
  required_providers {
    quantumapi = {
      source  = "victorZKov/quantumapi"
      version = "~> 0.1"
    }
  }
}

provider "quantumapi" {
  # api_key picked up from QAPI_API_KEY env var by default
  endpoint = "https://api.quantumapi.eu"
}
```

## Provider configuration

| Argument    | Required | Env var          | Description                                        |
| ----------- | -------- | ---------------- | -------------------------------------------------- |
| `api_key`   | yes      | `QAPI_API_KEY`   | API key (`qapi_sk_…`) with the right scopes.       |
| `endpoint`  | no       | `QAPI_ENDPOINT`  | Base URL. Defaults to `https://api.quantumapi.eu`. |
| `tenant_id` | no       | `QAPI_TENANT_ID` | Optional tenant override.                          |

## Resources

### `quantumapi_key`

Manages a cryptographic key in QuantumVault (NIST PQC + classical algorithms).

```hcl
resource "quantumapi_key" "app_signing" {
  name      = "app-signing-key"
  algorithm = "ML-DSA-65"
  key_type  = "asymmetric-signing"
}
```

### `quantumapi_api_key`

Manages a tenant API key. The plaintext key is returned only at creation —
guard the Terraform state accordingly.

```hcl
resource "quantumapi_api_key" "ci" {
  name             = "ci-pipeline"
  scopes           = ["secrets:read", "keys:use"]
  environment      = "production"
  allowed_ips      = ["203.0.113.0/24"]
  rate_limit_per_minute = 600
}
```

In-place updates are supported (PATCH `/api/v1/api-keys/{id}`).

### `quantumapi_rotation_policy`

Schedules automatic rotation of a key or secret.

```hcl
resource "quantumapi_rotation_policy" "monthly" {
  name        = "monthly-key-rotation"
  target_type = "CryptoKey"
  target_id   = quantumapi_key.app_signing.id
  frequency   = "Monthly"
  webhook_url = "https://hooks.example.com/qapi/rotated"
}
```

### `quantumapi_pki_ca`

Provisions a root or intermediate Certificate Authority. The backend
generates the RSA key pair and stores it encrypted at rest.

```hcl
resource "quantumapi_pki_ca" "root" {
  name           = "acme-root"
  organization   = "Acme Corp"
  country        = "EU"
  validity_years = 10
}

resource "quantumapi_pki_ca" "intermediate" {
  name           = "acme-services"
  parent_ca_id   = quantumapi_pki_ca.root.id
  validity_years = 5
}
```

### `quantumapi_pki_certificate`

Issues a leaf certificate from a CA. The private key is returned only at
issuance time — store `private_key_pem` securely.

```hcl
resource "quantumapi_pki_certificate" "svc" {
  ca_id         = quantumapi_pki_ca.intermediate.id
  common_name   = "svc.acme.example"
  dns_names     = ["svc.acme.example", "svc"]
  validity_days = 365
}
```

### `quantumapi_ssh_ca`

Provisions an SSH Certificate Authority for short-lived SSH user-cert
authentication.

```hcl
resource "quantumapi_ssh_ca" "users" {
  name                = "users-ssh-ca"
  key_type            = "ed25519"
  default_ttl_seconds = 28800   # 8h
  max_ttl_seconds     = 86400   # 24h
}

output "ssh_ca_public_key" {
  value = quantumapi_ssh_ca.users.public_key  # add to TrustedUserCAKeys
}
```

### `quantumapi_dynamic_secret_config`

Configures a backend that mints short-lived database credentials on demand.

```hcl
resource "quantumapi_dynamic_secret_config" "pg" {
  name                 = "pg-prod"
  backend_type         = "PostgreSql"
  connection_string    = var.pg_admin_dsn  # encrypted at rest by the backend
  creation_statement   = "CREATE USER \"{{name}}\" WITH PASSWORD '{{password}}'; GRANT readonly TO \"{{name}}\";"
  revocation_statement = "DROP USER \"{{name}}\";"
  default_ttl_seconds  = 3600
  max_ttl_seconds      = 86400
  max_leases           = 200
}
```

## Build

```bash
cd src/integrations/terraform-provider-quantumapi
go mod tidy
go build ./...
```

## Test

Unit tests (offline):

```bash
go test ./...
```

Acceptance tests (live API — gated behind `TF_ACC=1`):

```bash
TF_ACC=1 \
QAPI_API_KEY=qapi_sk_… \
QAPI_ENDPOINT=https://api.dev.quantumapi.eu \
  go test ./internal/provider/ -v -run '^TestAcc'
```

## Local development with `dev_overrides`

To use a locally-built binary without publishing to the registry, drop this in
your `~/.terraformrc`:

```hcl
provider_installation {
  dev_overrides {
    "quantumapi/quantumapi" = "/absolute/path/to/your/$GOBIN"
  }
  direct {}
}
```

Then `go install ./...` to drop a `terraform-provider-quantumapi` binary into
`$GOBIN` and run `terraform plan` against the example configurations under
`examples/`.

## Releasing

Releases are cut from the monorepo. Tagging `terraform-provider/vX.Y.Z`
runs [`.github/workflows/release-terraform-provider.yml`](../../../.github/workflows/release-terraform-provider.yml),
which:

1. Mirrors this directory to [`victorZKov/terraform-provider-quantumapi`](https://github.com/victorZKov/terraform-provider-quantumapi).
2. Pushes a `vX.Y.Z` tag on the standalone repo.
3. The standalone repo's own `.github/workflows/release.yml` then runs
   goreleaser, signs `SHA256SUMS` with GPG, and creates a GitHub release
   with binaries + checksums + signature attached.
4. The Terraform Registry polls the standalone repo every ~5 min and
   automatically publishes the new version at
   `https://registry.terraform.io/providers/victorZKov/quantumapi`.

```bash
# Cut a release
git tag terraform-provider/v0.1.0
git push origin terraform-provider/v0.1.0
```

### One-time setup

On the **monorepo** (`victorZKov/quantumapi`), Actions secret:

- `STANDALONE_TF_PUSH_TOKEN` — fine-grained PAT with `Contents: Read and write`
  AND `Workflows: Read and write` on `victorZKov/terraform-provider-quantumapi`
  (Workflows scope is required so `release.yml` can be synced; without it
  GitHub blocks the push).

On the **standalone repo** (`victorZKov/terraform-provider-quantumapi`), Actions secrets:

- `GPG_PRIVATE_KEY` — ASCII-armored private key (`gpg --armor --export-secret-keys $KEYID`).
- `GPG_PASSPHRASE` — passphrase for that key.

The corresponding **public key** must also be uploaded to the Terraform
Registry's "Manage Publishing" page for this provider — without that step
the Registry rejects the signed release.

## License

Apache-2.0 — see [LICENSE](LICENSE).
