# Minimal example. Run with:
#
#   QAPI_API_KEY=qapi_sk_… terraform plan

terraform {
  required_providers {
    quantumapi = {
      source  = "quantumapi/quantumapi"
      version = "~> 0.1"
    }
  }
}

provider "quantumapi" {
  endpoint = "https://api.quantumapi.eu"
  # api_key picked up from QAPI_API_KEY
}

resource "quantumapi_key" "example" {
  name      = "tf-example-key"
  algorithm = "ML-KEM-768"
  key_type  = "asymmetric-encryption"
}

data "quantumapi_public_key" "example" {
  id     = quantumapi_key.example.id
  format = "pem"
}

output "public_key_pem" {
  value = data.quantumapi_public_key.example.public_key
}
