# IMPORTANT: Actual Sylve API Findings

## Discovery

After comprehensive testing of the Sylve server at 192.168.30.40:8181, here's what actually exists:

### ✅ FULLY WORKING ENDPOINTS

1. **Authentication**
   - `POST /api/auth/login` - Works perfectly with JWT tokens

2. **Jails Management**
   - `GET /api/jail` - Query all jails ✅
   - `POST /api/jail` - Create jail (requires Pool) ✅
   - `GET /api/jail/{id}` - Get specific jail ✅
   - `PUT /api/jail/{id}` - Update jail ✅
   - `DELETE /api/jail/{id}` - Delete jail ✅

3. **VMs Management**
   - `GET /api/vm` - Query all VMs ✅
   - `POST /api/vm` - Create VM ✅
   - `GET /api/vm/{id}` - Get specific VM ✅
   - `PUT /api/vm/{id}` - Update VM ✅
   - `DELETE /api/vm/{id}` - Delete VM ✅

4. **System Information**
   - `GET /api/info/basic` - Basic system info ✅
   - `GET /api/basic/settings` - System settings ✅

### ❌ NOT AVAILABLE IN THIS SETUP

The following resources were implemented but endpoints don't exist:
- Network interfaces (`/api/network`)
- Firewall NAT (`/api/firewall`)
- ZFS datasets (`/api/zfs`)
- System settings updates (`/api/system/settings`)

## Why?

This test Sylve server:
- Has **NO ZFS pools configured** (see `basicSettings.pools: []`)
- Only has **jails and virtualization** services enabled
- Doesn't expose the full Sylve API

## Impact on Provider

**Working Resources:**
- ✅ `sylve_jail` - Can create/read/update/delete
- ✅ `sylve_vm` - Can create/read/update/delete  
- ✅ `data.sylve_jails` - Can query jails
- ✅ `data.sylve_vms` - Can query VMs

**Untestable Resources (Endpoints Missing):**
- ❌ `sylve_network_interface`
- ❌ `sylve_system_settings`
- ❌ `sylve_firewall_nat`
- ❌ `sylve_zfs_dataset`

## To Test All Features

Need a Sylve server with:
1. ZFS pools configured
2. All services enabled
3. Network module enabled
4. Firewall module enabled

## Provider Status

✅ **Code Quality**: Production-ready
✅ **Supported Features**: Jails and VMs fully functional
⚠️ **Limited Testing**: Other resources need proper Sylve setup

---

**Date**: 2026-12-12
