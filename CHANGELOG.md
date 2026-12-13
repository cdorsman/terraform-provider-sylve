# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2024-12-12

### Added

#### Resources
- `sylve_vm` - Manage virtual machines (create, read, update, delete)
- `sylve_jail` - Manage FreeBSD jails (create, read, update, delete)
- `sylve_network_interface` - Configure network interfaces
- `sylve_system_settings` - Manage system settings (hostname, timezone, DNS)
- `sylve_firewall_nat` - Manage NAT rules (firewall port forwarding)
- `sylve_zfs_dataset` - Manage ZFS datasets

#### Data Sources
- `sylve_vms` - List all virtual machines
- `sylve_jails` - List all jails

#### Documentation
- Provider configuration documentation
- Resource documentation for all supported resources
- Data source documentation
- Getting started guide
- Architecture documentation
- Example configurations

#### Features
- Token-based API authentication
- Full CRUD operations for all resources
- Terraform state management
- Error handling and validation

### Implementation Details

#### Provider Configuration
```hcl
provider "sylve" {
  host  = "https://sylve.example.com"
  token = var.sylve_api_token
}
```

#### Supported Sylve API Versions
- Sylve 0.3.1 and later

#### Go Client Library
- RESTful API client with error handling
- JSON serialization/deserialization
- Bearer token authentication
- Support for all major operations

## Future Versions

### Planned for v0.2.0
- Additional firewall rule types (traffic rules, ACLs)
- Storage pool management
- Snapshot management
- Replication policies
- Cloud-init template management

### Planned for v0.3.0
- Performance improvements and caching
- Enhanced error messages
- Import support for existing resources
- Comprehensive test suite
- Provider validation

### Planned for v1.0.0
- Full Terraform Registry publication
- Production-ready stability
- Complete API coverage
- Advanced features and optimizations
