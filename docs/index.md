# Sylve Provider

The Sylve provider is used to interact with Sylve, a lightweight GUI for managing Bhyve, Jails, ZFS, networking, and more on FreeBSD.

## Example Usage

```hcl
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
      version = "~> 0.1"
    }
  }
}

provider "sylve" {
  host  = "https://sylve.example.com"
  token = var.sylve_api_token
}

variable "sylve_api_token" {
  type      = string
  sensitive = true
}
```

## Argument Reference

* `host` - (Required) The base URL of the Sylve API (e.g., https://sylve.example.com). This can also be provided via the `SYLVE_HOST` environment variable.
* `token` - (Required) The API token for authentication with Sylve API. This can also be provided via the `SYLVE_TOKEN` environment variable.

## Environment Variables

The following environment variables are supported:

* `SYLVE_HOST` - The base URL of the Sylve API
* `SYLVE_TOKEN` - The API token for Sylve authentication

## Example with Environment Variables

```bash
export SYLVE_HOST="https://sylve.example.com"
export SYLVE_TOKEN="your-api-token"
```

## Authentication

The Sylve provider uses token-based authentication. To obtain an API token:

1. Log in to your Sylve instance
2. Navigate to Settings > API Tokens or similar
3. Generate a new API token
4. Use this token in your Terraform configuration

## Supported Resources

The following resources are supported by the Sylve provider:

* `sylve_vm` - Manage virtual machines
* `sylve_jail` - Manage jails (FreeBSD containers)
* `sylve_network_interface` - Configure network interfaces
* `sylve_system_settings` - Manage basic system settings

## Supported Data Sources

(Data sources will be added in future versions)

## Documentation

For more information about Sylve and its API, visit:
- Sylve Website: https://sylve.io
- API Reference: https://sylve.io/api-reference/
