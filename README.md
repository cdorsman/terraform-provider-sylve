# Terraform Provider for Sylve

A complete Terraform provider for managing Sylve infrastructure, including virtual machines, jails, networking, and system settings on FreeBSD.

## Overview

Sylve is a lightweight GUI for managing Bhyve virtual machines, FreeBSD jails, ZFS storage, and networking on FreeBSD systems. This Terraform provider enables infrastructure-as-code management of all Sylve resources through Terraform.

## Features

✅ **Virtual Machines** - Full lifecycle management of Bhyve VMs
✅ **Jails** - Create and manage FreeBSD jails
✅ **Network Interfaces** - Configure network settings
✅ **System Settings** - Manage hostname, timezone, DNS
✅ **Firewall NAT** - Create port forwarding rules
✅ **ZFS Datasets** - Manage storage with compression and quotas
✅ **Data Sources** - Query existing resources

## Quick Start

### Installation

```bash
# Clone the repository
git clone https://github.com/AlchemillaHQ/terraform-provider-sylve.git
cd terraform-provider-sylve

# Build the provider
go build -o terraform-provider-sylve

# Install to Terraform plugins directory
mkdir -p ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
mv terraform-provider-sylve ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
```

### Configuration

Create a `main.tf` file:

```hcl
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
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

# Create a virtual machine
resource "sylve_vm" "web" {
  name        = "web-server"
  description = "Production web server"
  cpus        = 4
  ram         = 4294967296  # 4GB
}

# Create a jail
resource "sylve_jail" "app" {
  name        = "app-server"
  description = "Application server"
  hostname    = "app.local"
  cpus        = 2
  ram         = 2147483648  # 2GB
}
```

### Usage

```bash
# Initialize Terraform
terraform init

# Plan infrastructure changes
terraform plan

# Apply configuration
terraform apply

# Destroy infrastructure
terraform destroy
```

## Supported Resources

### Virtual Machines
- **Resource**: `sylve_vm`
- **Operations**: Create, Read, Update, Delete
- **Features**: CPU/RAM allocation, descriptions, status monitoring

### Jails
- **Resource**: `sylve_jail`
- **Operations**: Create, Read, Update, Delete
- **Features**: Hostname configuration, resource limits, container management

### Network Interfaces
- **Resource**: `sylve_network_interface`
- **Operations**: Configure IP, netmask, gateway, MTU
- **Features**: Static IP, DHCP support, interface management

### System Settings
- **Resource**: `sylve_system_settings`
- **Operations**: Configure hostname, timezone, DNS
- **Features**: System-wide configuration

### Firewall NAT
- **Resource**: `sylve_firewall_nat`
- **Operations**: Create, Read, Update, Delete rules
- **Features**: Port forwarding, protocol selection

### ZFS Datasets
- **Resource**: `sylve_zfs_dataset`
- **Operations**: Create, configure, manage
- **Features**: Compression, quotas, deduplication, encryption

## Supported Data Sources

### Virtual Machines
- **Data Source**: `sylve_vms`
- **Operations**: List all VMs with details
- **Use Cases**: Discovery, resource selection

### Jails
- **Data Source**: `sylve_jails`
- **Operations**: List all jails with details
- **Use Cases**: Discovery, resource selection

## Documentation

- [Provider Documentation](docs/index.md) - Overview and configuration
- [Getting Started Guide](docs/GETTING_STARTED.md) - Complete setup instructions
- [Architecture Guide](docs/ARCHITECTURE.md) - Design and implementation details
- [Resource Documentation](docs/resources/) - Individual resource guides
- [Data Source Documentation](docs/data-sources/) - Data source guides

## Examples

### Complete Infrastructure Setup

```hcl
# System configuration
resource "sylve_system_settings" "main" {
  hostname    = "prod-host"
  timezone    = "UTC"
  dns_servers = ["8.8.8.8", "8.8.4.4"]
}

# Network configuration
resource "sylve_network_interface" "lan" {
  name       = "em0"
  ip_address = "192.168.1.10"
  netmask    = "255.255.255.0"
  gateway    = "192.168.1.1"
}

# Production VMs
resource "sylve_vm" "web" {
  name  = "web-server"
  cpus  = 8
  ram   = 8589934592  # 8GB
}

resource "sylve_vm" "db" {
  name  = "database-server"
  cpus  = 16
  ram   = 17179869184  # 16GB
}

# Application jails
resource "sylve_jail" "api" {
  name     = "api-server"
  hostname = "api.internal"
  cpus     = 4
  ram      = 4294967296  # 4GB
}

# Port forwarding
resource "sylve_firewall_nat" "web" {
  name          = "web-redirect"
  protocol      = "tcp"
  dest_port     = "80"
  redirect_ip   = "192.168.1.100"
  redirect_port = "8080"
}

# Storage management
resource "sylve_zfs_dataset" "storage" {
  name       = "tank/storage"
  pool       = "tank"
  compress   = "lz4"
  quota_gb   = 100
  mountpoint = "/mnt/storage"
}
```

## Environment Variables

You can configure the provider using environment variables:

```bash
export SYLVE_HOST="https://sylve.example.com"
export SYLVE_TOKEN="your-api-token"
```

## Requirements

- Terraform >= 1.0
- Sylve >= 0.3.1
- Go >= 1.21 (for building from source)

## Building from Source

```bash
# Clone repository
git clone https://github.com/AlchemillaHQ/terraform-provider-sylve.git
cd terraform-provider-sylve

# Build
go build -o terraform-provider-sylve

# Test
go test ./...

# Run
./terraform-provider-sylve -debug
```

## Troubleshooting

### "Provider not found" Error

Ensure the provider binary is in the correct location:

```bash
~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/<os>_<arch>/terraform-provider-sylve
```

### Authentication Errors

Verify your Sylve host and token:

```bash
export SYLVE_HOST="https://your-sylve-instance.example.com"
export SYLVE_TOKEN="your-api-token"
curl -H "Authorization: Bearer $SYLVE_TOKEN" $SYLVE_HOST/health/basic
```

### API Connection Issues

Check that your Sylve instance is running and accessible:

```bash
curl -k https://your-sylve-instance.example.com/health/http
```

## Contributing

Contributions are welcome! Please submit pull requests to the GitHub repository.

## License

This provider is licensed under the Apache 2.0 License.

## Support

- **GitHub Issues**: https://github.com/AlchemillaHQ/terraform-provider-sylve/issues
- **Sylve Documentation**: https://sylve.io
- **Sylve API Reference**: https://sylve.io/api-reference/
- **Terraform Documentation**: https://www.terraform.io/docs

---

**Status**: Complete for initial release (v0.1.0)
**Last Updated**: December 2024
**Provider Namespace**: alchemilla.io/sylve/sylve
