# Terraform Provider for Sylve - Architecture & Implementation Guide

## Overview

This is a complete Terraform provider for Sylve, enabling infrastructure-as-code management of FreeBSD-based virtualization and container infrastructure. The provider is built using the Terraform Plugin Framework.

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Terraform Provider                       │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐       │
│  │  Resources   │  │ Data Sources │  │ Validation   │       │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘       │
│         │                  │                  │               │
│  ┌──────────────────────────────────────────────────┐        │
│  │        Terraform Plugin Framework                │        │
│  │   - Resource Management                          │        │
│  │   - Configuration Parsing                        │        │
│  │   - State Management                             │        │
│  └──────┬───────────────────────────────────────────┘        │
│         │                                                     │
│  ┌──────────────────────────────────────────────────┐        │
│  │          Sylve API Client Library                │        │
│  │   - HTTP Request Handling                        │        │
│  │   - Authentication (Bearer Token)                │        │
│  │   - JSON Serialization/Deserialization          │        │
│  │   - Error Handling                               │        │
│  └──────┬───────────────────────────────────────────┘        │
│         │                                                     │
└─────────┼─────────────────────────────────────────────────────┘
          │
          └────────► Sylve API (REST)
                    https://sylve.example.com
```

## Project Structure

```
terraform-provider-sylve/
├── main.go                         # Provider entrypoint
├── go.mod                          # Go module definition
├── go.sum                          # Go dependencies
├── internal/
│   ├── provider/
│   │   ├── provider.go             # Provider configuration
│   │   ├── resource_vm.go          # VM resource
│   │   ├── resource_jail.go        # Jail resource
│   │   ├── resource_network_interface.go
│   │   ├── resource_system_settings.go
│   │   ├── resource_firewall_nat.go
│   │   └── provider_test.go
│   └── client/
│       └── client.go               # Sylve API client
├── docs/
│   ├── index.md                    # Provider documentation
│   ├── GETTING_STARTED.md          # Getting started guide
│   └── resources/
│       ├── vm.md
│       ├── jail.md
│       ├── network_interface.md
│       ├── system_settings.md
│       └── firewall_nat.md
├── examples/
│   └── main.tf                     # Example configuration
└── README.md                       # Project README
```

## Supported Resources

### Virtual Machines (sylve_vm)
- **Description**: Manages Bhyve-based virtual machines
- **Operations**: Create, Read, Update, Delete
- **Key Attributes**: name, description, CPUs, RAM, status

### Jails (sylve_jail)
- **Description**: Manages FreeBSD jails (lightweight containers)
- **Operations**: Create, Read, Update, Delete
- **Key Attributes**: name, description, hostname, CPUs, RAM, status

### Network Interfaces (sylve_network_interface)
- **Description**: Configures network interfaces on the host
- **Operations**: Create, Read, Update, Delete
- **Key Attributes**: name, IP address, netmask, gateway, MTU, status

### System Settings (sylve_system_settings)
- **Description**: Manages basic system settings
- **Operations**: Create (configure), Read, Update
- **Key Attributes**: hostname, timezone, DNS servers

### Firewall NAT Rules (sylve_firewall_nat)
- **Description**: Manages network address translation rules
- **Operations**: Create, Read, Update, Delete
- **Key Attributes**: name, protocol, source/dest IP, redirect IP/port

## API Client Design

The client library (`internal/client/client.go`) provides:

### Core Features
1. **HTTP Client**: Wraps Go's http.Client with Sylve-specific headers
2. **Authentication**: Bearer token-based authentication
3. **Error Handling**: Structured error responses
4. **Serialization**: JSON marshaling/unmarshaling

### Client Methods

#### VM Operations
```go
CreateVM(vm *VMCreateRequest) (*VM, error)
GetVM(rid string) (*VM, error)
UpdateVM(rid string, updates map[string]interface{}) (*VM, error)
DeleteVM(rid string) error
ListVMs() ([]VM, error)
```

#### Jail Operations
```go
CreateJail(jail *JailCreateRequest) (*Jail, error)
GetJail(ctid string) (*Jail, error)
UpdateJail(ctid string, updates map[string]interface{}) (*Jail, error)
DeleteJail(ctid string) error
ListJails() ([]Jail, error)
```

#### Network Operations
```go
GetNetworkInterface(name string) (*NetworkInterface, error)
UpdateNetworkInterface(name string, updates *NetworkInterfaceUpdateRequest) (*NetworkInterface, error)
ListNetworkInterfaces() ([]NetworkInterface, error)
```

#### System Operations
```go
GetSystemSettings() (*SystemSettings, error)
UpdateSystemSettings(settings *SystemSettings) (*SystemSettings, error)
```

## Resource Implementation Pattern

Each resource follows this pattern:

```go
type ResourceNameResource struct {
    client *client.Client
}

type ResourceNameModel struct {
    // Terraform schema fields
}

// Metadata - returns resource type name
func (r *ResourceNameResource) Metadata(...) { }

// Schema - defines resource configuration
func (r *ResourceNameResource) Schema(...) { }

// Configure - receives client from provider
func (r *ResourceNameResource) Configure(...) { }

// Create - creates new resource
func (r *ResourceNameResource) Create(...) { }

// Read - reads resource state
func (r *ResourceNameResource) Read(...) { }

// Update - updates existing resource
func (r *ResourceNameResource) Update(...) { }

// Delete - deletes resource
func (r *ResourceNameResource) Delete(...) { }
```

## Authentication Flow

1. Provider receives `host` and `token` configuration
2. Provider creates client with these credentials
3. Client includes Bearer token in Authorization header
4. All API requests are authenticated with the token

```
Terraform Config
    ↓
Provider Configuration
    ↓
Create Client(host, token)
    ↓
HTTP Request + Bearer Token
    ↓
Sylve API
    ↓
Response (JSON)
    ↓
Parse to Go struct
    ↓
Update Terraform State
```

## Error Handling

The provider handles errors at multiple levels:

1. **Provider Level**: Configuration validation, client creation
2. **API Level**: HTTP errors, API error responses
3. **Resource Level**: CRUD operation failures
4. **State Level**: Terraform state management errors

Error responses from the API are structured as:
```json
{
  "code": "ERROR_CODE",
  "message": "Human readable error message",
  "details": "Additional error details"
}
```

## Extension Points

### Adding New Resources

1. Create `internal/provider/resource_<name>.go`
2. Implement the resource interface
3. Add client methods in `internal/client/client.go`
4. Register in `provider.go` Resources() method
5. Add documentation in `docs/resources/<name>.md`

### Adding New Data Sources

1. Create `internal/provider/data_source_<name>.go`
2. Implement the data source interface
3. Add client methods as needed
4. Register in `provider.go` DataSources() method
5. Add documentation in `docs/data-sources/<name>.md`

## Configuration Examples

### Basic Setup
```hcl
provider "sylve" {
  host  = "https://sylve.example.com"
  token = var.sylve_token
}
```

### With Environment Variables
```bash
export SYLVE_HOST="https://sylve.example.com"
export SYLVE_TOKEN="your-token"
```

### Complete Infrastructure
```hcl
# Configure system
resource "sylve_system_settings" "main" {
  hostname    = "prod-host"
  timezone    = "UTC"
  dns_servers = ["8.8.8.8", "8.8.4.4"]
}

# Configure network
resource "sylve_network_interface" "lan" {
  name       = "em0"
  ip_address = "192.168.1.10"
  netmask    = "255.255.255.0"
  gateway    = "192.168.1.1"
}

# Create infrastructure
resource "sylve_vm" "web" {
  name  = "web-server"
  cpus  = 4
  ram   = 4294967296
}

resource "sylve_jail" "app" {
  name     = "app-server"
  hostname = "app.local"
  cpus     = 2
  ram      = 2147483648
}
```

## Supported Sylve API Endpoints

The provider currently supports these Sylve API endpoints:

- **VMs**: `/vm` (list, create), `/vm/{rid}` (get, update, delete)
- **Jails**: `/jail` (list, create), `/jail/{ctid}` (get, update, delete)
- **Network**: `/network/interface` (list, get), `/network/interface/{name}/l3` (update)
- **System**: `/basic/settings` (get, update)
- **Firewall**: `/network/firewall/nat` (get, post, put, delete)

## Future Enhancements

1. **Data Sources**: Implement data sources for read-only information
2. **Additional Resources**: 
   - Firewall rules
   - Storage management
   - Snapshots
   - Replication policies
3. **Validation**: Provider-side validation of configuration
4. **Import**: Import existing resources from Sylve
5. **Testing**: Comprehensive test coverage
6. **Performance**: Caching and optimization
7. **Logging**: Enhanced debug logging

## Development Workflow

### Building
```bash
go build -o terraform-provider-sylve
```

### Testing
```bash
go test ./...
```

### Code Quality
```bash
go fmt ./...
go vet ./...
```

### Running Provider
```bash
./terraform-provider-sylve -debug
```

## References

- **Sylve API**: https://sylve.io/api-reference/
- **Terraform Framework**: https://github.com/hashicorp/terraform-plugin-framework
- **Go HTTP**: https://golang.org/pkg/net/http/
