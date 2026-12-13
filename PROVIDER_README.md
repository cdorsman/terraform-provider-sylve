# Terraform Provider for Sylve

A Terraform provider for managing Sylve infrastructure, including virtual machines, jails, networking, and system settings.

## Overview

Sylve is a lightweight GUI for managing Bhyve, Jails, ZFS, networking, and more on FreeBSD. This Terraform provider enables infrastructure-as-code management of Sylve resources.

## Supported Resources

- **sylve_vm**: Manage virtual machines
- **sylve_jail**: Manage jails (FreeBSD containers)
- **sylve_network_interface**: Configure network interfaces
- **sylve_system_settings**: Manage basic system settings

## Requirements

- Terraform >= 1.0
- Sylve API >= 0.3.1
- Go >= 1.21 (for building from source)

## Installation

### Using Terraform CLI

Add the provider to your Terraform configuration:

```hcl
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
      version = "~> 0.1"
    }
  }
}
```

### Building from Source

```bash
git clone https://github.com/AlchemillaHQ/terraform-provider-sylve.git
cd terraform-provider-sylve
go install
```

## Configuration

### Provider Configuration

```hcl
provider "sylve" {
  host  = "https://your-sylve-instance.example.com"
  token = var.sylve_api_token
}
```

### Environment Variables

Alternatively, you can configure the provider using environment variables:

```bash
export SYLVE_HOST="https://your-sylve-instance.example.com"
export SYLVE_TOKEN="your-api-token"
```

## Examples

### Create a Virtual Machine

```hcl
resource "sylve_vm" "example" {
  name        = "example-vm"
  description = "Example virtual machine"
  cpus        = 4
  ram         = 4294967296  # 4 GB in bytes
}
```

### Create a Jail

```hcl
resource "sylve_jail" "example" {
  name        = "example-jail"
  description = "Example jail"
  hostname    = "example-jail.local"
  cpus        = 2
  ram         = 1073741824  # 1 GB in bytes
}
```

### Configure Network Interface

```hcl
resource "sylve_network_interface" "eth0" {
  name       = "em0"
  ip_address = "192.168.1.10"
  netmask    = "255.255.255.0"
  gateway    = "192.168.1.1"
  mtu        = 1500
}
```

### Configure System Settings

```hcl
resource "sylve_system_settings" "main" {
  hostname   = "my-freebsd-host"
  timezone   = "UTC"
  dns_servers = ["8.8.8.8", "8.8.4.4"]
}
```

## Troubleshooting

### Authentication Error

If you receive an authentication error, verify:
1. Your Sylve API token is correct
2. The token has sufficient permissions
3. The host URL is reachable

```bash
curl -H "Authorization: Bearer YOUR_TOKEN" https://your-sylve-instance.example.com/health/basic
```

### API Connection Issues

Ensure the Sylve API is accessible:

```bash
curl -k https://your-sylve-instance.example.com/health/http
```

## Development

### Building

```bash
go build -o terraform-provider-sylve
```

### Testing

```bash
go test -v ./...
```

## Contributing

Contributions are welcome! Please submit pull requests to the GitHub repository.

## License

This provider is licensed under the Apache 2.0 License.

## Support

For issues and questions:
- GitHub Issues: https://github.com/AlchemillaHQ/terraform-provider-sylve/issues
- Sylve Documentation: https://sylve.io
- Sylve API Reference: https://sylve.io/api-reference/
