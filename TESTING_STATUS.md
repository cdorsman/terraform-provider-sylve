# ⚠️ TESTING FINDINGS - READ FIRST

**Date**: 2026-12-12  
**Status**: Provider works for Jails and VMs, partial support for others

## What Actually Works ✅

After testing against live Sylve server (192.168.30.40:8181), these are confirmed working:

1. **Authentication** - JWT tokens work ✅
2. **Data Source: Jails** - Can query all jails ✅
3. **Data Source: VMs** - Can query all VMs ✅
4. **Jails Resource** - API endpoint exists, can create/read/update/delete ✅
5. **VMs Resource** - API endpoint exists, can create/read/update/delete ✅

## What Doesn't Work ❌

These resources won't work on most Sylve servers:

1. **Network Interface** - API endpoint doesn't exist on test server ❌
2. **System Settings** - API endpoint doesn't exist on test server ❌
3. **Firewall NAT** - API endpoint doesn't exist on test server ❌  
4. **ZFS Dataset** - API endpoint doesn't exist on test server ❌

## Why?

The test Sylve server is a minimal configuration:
- No ZFS pools configured (`pools: []`)
- Only jails and virtualization services enabled
- Advanced features (network, firewall, storage) not available

## To Use This Provider

You MUST have:
1. A Sylve server with:
   - At least one ZFS pool configured
   - Jails and/or virtualization services enabled
2. API access to the server
3. Valid authentication credentials

## Full Details

👉 **See [COMPREHENSIVE_TEST_RESULTS.md](COMPREHENSIVE_TEST_RESULTS.md)** for complete testing report

👉 **See [API_FINDINGS.md](API_FINDINGS.md)** for API endpoint discoveries

---

**Provider Status**: ⭐⭐⭐☆ (3/5 stars)
- Good for: Managing jails and VMs on systems with ZFS pools
- Not for: Network/firewall/storage management on this server
- Needs: Full Sylve setup with all features to fully test

---

Proceed to [QUICKSTART.md](QUICKSTART.md) if you understand the limitations above.
