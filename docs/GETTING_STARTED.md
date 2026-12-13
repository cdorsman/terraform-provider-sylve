# Getting Started with Terraform Provider for Sylve

## Prerequisites

1. A running Sylve instance (Sylve 0.3.1 or later)
2. API token from your Sylve instance
3. Terraform >= 1.0

## Installation Steps

### Step 1: Install the Provider

You can install the provider from your local build or from Terraform Registry (once published).

#### Option A: Local Build

```bash
git clone https://github.com/AlchemillaHQ/terraform-provider-sylve.git
cd terraform-provider-sylve
go build -o terraform-provider-sylve
mkdir -p ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
mv terraform-provider-sylve ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
```

#### Option B: From Terraform Registry

Once published, add this to your terraform configuration:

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

### Step 2: Configure the Provider

Create a `terraform.tfvars` or `.auto.tfvars` file:

```hcl
sylve_api_token = "your-api-token-here"
```

### Step 3: Create Your First Configuration

Create a file named `main.tf`:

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

# Create a virtual machine
resource "sylve_vm" "web_server" {
  name        = "web-server-01"
  description = "Web server VM"
  cpus        = 4
  ram         = 4294967296  # 4GB
}

# Create a jail
resource "sylve_jail" "app_server" {
  name        = "app-jail"
  description = "Application server"
  hostname    = "app.local"
  cpus        = 2
  ram         = 2147483648  # 2GB
}
```

### Step 4: Initialize Terraform

```bash
terraform init
```

### Step 5: Plan Your Infrastructure

```bash
terraform plan
```

### Step 6: Apply Your Configuration

```bash
terraform apply
```

## Examples

### Complete Infrastructure Setup

```hcl
provider "sylve" {
  host  = "https://sylve.example.com"
  token = var.sylve_api_token
}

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
  mtu        = 1500
}

# Virtual machines
resource "sylve_vm" "web" {
  name        = "web-server"
  description = "Production web server"
  cpus        = 8
  ram         = 8589934592  # 8GB
}

resource "sylve_vm" "db" {
  name        = "database-server"
  description = "Database server"
  cpus        = 16
  ram         = 17179869184  # 16GB
}

# Jails for applications
resource "sylve_jail" "api" {
  name        = "api-server"
  hostname    = "api.internal"
  cpus        = 4
  ram         = 4294967296  # 4GB
}

resource "sylve_jail" "cache" {
  name        = "cache-server"
  hostname    = "cache.internal"
  cpus        = 2
  ram         = 2147483648  # 2GB
}
```

## Common Operations

### View Current State

```bash
terraform show
```

### Destroy All Resources

```bash
terraform destroy
```

### Update a Resource

Edit your `.tf` file and run:

```bash
terraform plan
terraform apply
```

### Import Existing Resources

If you have existing resources created outside of Terraform:

```bash
terraform import sylve_vm.web <vm-rid>
terraform import sylve_jail.app <jail-ctid>
```

## Troubleshooting

### "Provider not found" Error

Ensure the provider binary is in the correct location:

```bash
~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/<os>_<arch>/terraform-provider-sylve
```

Replace `<os>_<arch>` with your platform (e.g., `linux_amd64`, `darwin_arm64`).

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

## Support & Documentation

- **Sylve API Reference**: https://sylve.io/api-reference/
- **Terraform Documentation**: https://www.terraform.io/docs
- **Provider GitHub**: https://github.com/AlchemillaHQ/terraform-provider-sylve
