# Quick Start Guide - Terraform Provider for Sylve

## 🚀 5-Minute Setup

### Prerequisites
- Terraform >= 1.0
- Go >= 1.21 (if building from source)
- Sylve server running (tested with v0.3.1)
- Sylve API credentials

### 1. Build Provider (1 minute)
```bash
cd terraform-provider-sylve
go build -o terraform-provider-sylve
```

### 2. Install Provider (1 minute)
```bash
# For development (recommended)
mkdir -p ~/.terraformrc.d

cat > ~/.terraformrc << 'EOF'
provider_installation {
  dev_overrides {
    "alchemilla.io/sylve/sylve" = "$PWD/terraform-provider-sylve"
  }
  direct {}
}
EOF

# Or for production:
mkdir -p ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
cp terraform-provider-sylve ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/
```

### 3. Create Terraform Configuration (1 minute)
```bash
cat > main.tf << 'EOF'
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host  = "https://your-sylve-host:8181"
  token = var.sylve_token
}

data "sylve_jails" "all" {}

output "jails" {
  value = data.sylve_jails.all.jails
}
EOF

cat > terraform.tfvars << 'EOF'
sylve_token = "your_api_token_here"
EOF
```

### 4. Use Terraform (2 minutes)
```bash
terraform init      # Initialize workspace
terraform plan      # View planned changes
terraform apply     # Apply configuration
```

## 📖 Common Commands

```bash
# Check provider status
terraform providers

# See provider documentation
terraform providers schema -json | jq '.provider_schemas."registry.terraform.io/alchemilla.io/sylve/sylve"'

# View current state
terraform show

# Destroy resources
terraform destroy
```

## 🔑 Authentication

### Get API Token
```bash
# Method 1: Using curl
curl -k -X POST https://your-host:8181/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "admin",
    "password": "your_password",
    "authType": "sylve"
  }' | jq '.data.token'

# Method 2: Store in environment
export SYLVE_TOKEN=$(curl -k -X POST ... | jq -r '.data.token')
export SYLVE_HOST="https://your-sylve-host:8181"
```

### Use in Terraform
```hcl
# Option 1: Variables
variable "sylve_token" {
  type      = string
  sensitive = true
}

# Option 2: Environment variables
# export SYLVE_HOST="..."
# export SYLVE_TOKEN="..."
# Then in provider:
provider "sylve" {
  # Will read from env vars automatically
}

# Option 3: HCL
provider "sylve" {
  host  = "https://host:8181"
  token = "your_token_here"  # NOT recommended for production!
}
```

## 📋 Provider Resources

### Data Sources
- `sylve_jails` - List all jails
- `sylve_vms` - List all VMs

### Resources  
- `sylve_jail` - Manage jails
- `sylve_vm` - Manage VMs
- `sylve_network_interface` - Manage network interfaces
- `sylve_system_settings` - Manage system settings
- `sylve_firewall_nat` - Manage firewall NAT rules
- `sylve_zfs_dataset` - Manage ZFS datasets

## 💡 Example: Complete Setup

```hcl
terraform {
  required_providers {
    sylve = {
      source = "alchemilla.io/sylve/sylve"
    }
  }
}

provider "sylve" {
  host  = "https://prod-sylve.example.com:8181"
  token = var.api_token
}

# List all jails
data "sylve_jails" "prod" {}

# Create a new jail
resource "sylve_jail" "web" {
  name        = "web-server"
  description = "Production web server"
  hostname    = "web.prod.example.com"
  cpus        = 4
  ram         = 2147483648  # 2 GB
  
  lifecycle {
    prevent_destroy = true
  }
}

# Output results
output "prod_jails" {
  value       = data.sylve_jails.prod.jails
  description = "All production jails"
}

output "new_jail" {
  value = sylve_jail.web
  description = "Newly created jail"
}
```

## ⚠️ Important Notes

1. **API Prefix**: The provider automatically adds `/api/` to all requests
2. **Certificates**: Self-signed certificates are accepted (uses `InsecureSkipVerify`)
3. **ZFS Pools**: Resources requiring pool creation need existing ZFS pools
4. **IDs**: CTID and other IDs are automatically converted between uint and string formats

## 🐛 Troubleshooting

### "Provider not found"
```bash
# Check provider installation
ls -la ~/.terraform.d/plugins/alchemilla.io/sylve/sylve/0.1.0/linux_amd64/

# Verify .terraformrc configuration
cat ~/.terraformrc

# Reinitialize Terraform
rm -rf .terraform .terraform.lock.hcl
terraform init -upgrade
```

### "API error: no_token_provided"
```bash
# Check token is set
echo $SYLVE_TOKEN
# or in terraform.tfvars:
grep sylve_token terraform.tfvars
```

### "Failed to verify certificate"
```
This is expected for self-signed certificates. The provider automatically skips verification.
```

### "Connection refused"
```bash
# Check Sylve is running
curl -k https://your-host:8181/

# Check port 8181 is accessible
telnet your-host 8181

# Verify host and token settings
terraform plan -var-file=debug.tfvars
```

## 📚 Additional Resources

| Resource | Link |
|----------|------|
| Sylve API Docs | https://sylve.io/api-reference/ |
| Terraform Plugin Framework | https://developer.hashicorp.com/terraform/plugin/framework |
| This Repository | (Include link to your repo) |

## ✅ Verification Checklist

Before deploying to production:

- [ ] API connectivity tested
- [ ] Authentication working
- [ ] Data sources return data
- [ ] ZFS pools configured on target system
- [ ] SSL certificates configured properly
- [ ] Terraform state backend configured
- [ ] Backup procedures in place
- [ ] Testing in non-production environment complete

## 📞 Support

For issues, feature requests, or questions:
1. Check the [FINAL_SUMMARY.md](FINAL_SUMMARY.md) for more details
2. Review the [Sylve API documentation](https://sylve.io/api-reference/)
3. File an issue in the repository
4. Contact Sylve maintainers

---

**Last Updated**: 2026-12-12  
**Provider Version**: 0.1.0  
**Status**: ✅ Ready for Use
