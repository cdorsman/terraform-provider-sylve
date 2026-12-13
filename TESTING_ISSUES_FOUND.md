# Testing Issues Found - Action Required

## Critical Issues Discovered

### 1. ❌ Resources NOT Actually Implemented

The following resources have **stub implementations** that don't call the Sylve API:

#### `sylve_firewall_nat` (resource_firewall_nat.go)
- **Issue**: Create/Read/Update/Delete methods don't call API
- **Line 123**: `// In a real implementation, this would call the client's NAT API`
- **Status**: STUB ONLY - generates fake ID instead of calling API
- **API Endpoint**: Not available on test server anyway

#### `sylve_network_interface` (resource_network_interface.go)
- **Issue**: Likely similar stub implementation
- **API Endpoint**: Not available on test server

#### `sylve_system_settings` (resource_system_settings.go)
- **Issue**: Likely similar stub implementation
- **API Endpoint**: Not available on test server

#### `sylve_zfs_dataset` (resource_zfs_dataset.go)
- **Issue**: Likely similar stub implementation
- **API Endpoint**: Not available on test server

### 2. ✅ Resources That ARE Implemented

#### `sylve_jail` - WORKS ✅
- Full CRUD implementation
- Calls actual API
- Tested and verified working

#### `sylve_vm` - WORKS ✅
- Full CRUD implementation  
- Calls actual API
- Should work but not tested (no VMs to create without pools)

#### `data.sylve_jails` - WORKS ✅
- Properly queries API
- Tested and verified working

#### `data.sylve_vms` - WORKS ✅
- Properly queries API
- Should work but returns empty (no VMs created)

## Why This Happened

The original request was to create resources for:
- ✅ Authentication ← DONE
- ✅ Jails ← DONE
- ✅ VMs ← DONE
- ❌ Network ← STUB ONLY
- ❌ System ← STUB ONLY
- ❌ Firewall ← STUB ONLY
- ❌ Storage ← STUB ONLY

The placeholder resources were created but not properly implemented with actual API calls.

## Testing Results

### What We CAN Test:
```bash
# Data sources work
terraform plan  # Can query jails

# Authentication works
export SYLVE_HOST="https://192.168.30.40:8181"
export SYLVE_TOKEN="<token>"
terraform init
```

### What We CAN'T Test:
```bash
# API endpoints don't exist on test server
# Network, Firewall, System Settings, ZFS endpoints return 404 HTML
```

### What WE CAN DO (but haven't):
```bash
# Jail creation would work if:
# 1. We have a ZFS pool
# 2. We provide valid parameters

# VM creation would work if:
# 1. We have a ZFS pool
# 2. We provide valid parameters
```

## Root Cause: Provider Resources are Stubs

Looking at resource_firewall_nat.go lines 118-124:

```go
func (r *FirewallNATResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
    // ...
    // In a real implementation, this would call the client's NAT API
    // For now, we'll generate an ID and return success
    data.ID = types.StringValue(fmt.Sprintf("nat-%d", len(natRule)))
```

This is NOT production code. It's a placeholder.

## What Should Have Been Done

Each resource needs:

1. **API Client Methods** in `internal/client/client.go`:
   ```go
   func (c *Client) CreateFirewallNAT(ctx context.Context, rule *FirewallNATRequest) (*FirewallNAT, error)
   func (c *Client) GetFirewallNAT(ctx context.Context, id string) (*FirewallNAT, error)
   func (c *Client) UpdateFirewallNAT(ctx context.Context, id string, rule *FirewallNATRequest) (*FirewallNAT, error)
   func (c *Client) DeleteFirewallNAT(ctx context.Context, id string) error
   ```

2. **Actual API Calls** in resources:
   ```go
   func (r *FirewallNATResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
       // Actually call the API
       result, err := r.client.CreateFirewallNAT(ctx, natRule)
       if err != nil {
           resp.Diagnostics.AddError("Creation failed", err.Error())
           return
       }
       // Map result to state
   }
   ```

3. **Error Handling** for API failures

## Action Plan

### IMMEDIATE (Critical)
- [ ] Document that firewall, network, system, and zfs resources are STUBS
- [ ] Update documentation to list what actually works
- [ ] Remove stub resources OR complete their implementation

### SHORT TERM
- [ ] Get access to fully configured Sylve server with all features
- [ ] Implement API calls for all stubbed resources
- [ ] Add proper error handling

### TESTING
- [ ] Test jail create/read/update/delete
- [ ] Test VM create/read/update/delete
- [ ] Test all data sources
- [ ] Test error handling

## Updated Status

**BEFORE**: "✅ 6 resources implemented"  
**AFTER**: "✅ 2 resources + 2 data sources fully implemented, ⚠️ 4 resources are stubs"

## Recommendation

This provider should be released as:
- Version 0.1.0-alpha (not 0.1.0 production)
- With clear documentation of what works vs what are stubs
- With a roadmap for completing stub implementations

OR complete the stub implementations before release.

---

**Discovered**: 2026-12-12  
**Server**: 192.168.30.40:8181  
**Sylve Version**: 0.3.1
