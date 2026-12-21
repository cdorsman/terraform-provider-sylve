package provider

import (
	"context"
	"fmt"
	"net/netip"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-sylve/internal/client"
)

// importNumericID sets the id attribute from a numeric import ID. title names the error when the ID is not numeric.
func importNumericID(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse, title string) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(title, fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

// configureClient returns the API client stored in provider data. It returns nil while the provider is not yet configured.
func configureClient(providerData any, kind string, diags *diag.Diagnostics) *client.Client {
	if providerData == nil {
		return nil
	}

	c, ok := providerData.(*client.Client)
	if !ok {
		diags.AddError(
			fmt.Sprintf("Unexpected %s Configure Type", kind),
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", providerData),
		)
	}
	return c
}

// updateVMCloudInit writes cloud-init settings to a shut-off VM. Values that are
// null or unknown keep the VM's current setting, because Sylve replaces all three
// fields at once.
func updateVMCloudInit(c *client.Client, rid uint, userData, metaData, networkConfig types.String) error {
	vm, err := c.GetVM(rid)
	if err != nil {
		return err
	}

	data := vm.CloudInitData
	if isKnownString(userData) {
		data = userData.ValueString()
	}
	metadata := vm.CloudInitMetaData
	if isKnownString(metaData) {
		metadata = metaData.ValueString()
	}
	network := vm.CloudInitNetworkConfig
	if isKnownString(networkConfig) {
		network = networkConfig.ValueString()
	}

	return c.UpdateVMCloudInit(rid, data, metadata, network)
}

func isKnownString(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown()
}

// NetplanStaticConfig renders a cloud-init network-config (version 2, netplan
// format) that gives one interface a static IPv4 address, an optional default
// route and optional DNS servers. The address must be in CIDR form. The gateway
// must lie inside the address's subnet.
func NetplanStaticConfig(iface, cidr, gateway string, dns []string) (string, error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil || !prefix.Addr().Is4() {
		return "", fmt.Errorf("ipv4_address %q must be an IPv4 address in CIDR form, for example 10.10.10.50/24", cidr)
	}

	var b strings.Builder
	fmt.Fprintf(&b, "version: 2\nethernets:\n  %s:\n    addresses:\n      - %s\n", iface, prefix.String())

	if gateway != "" {
		gw, err := netip.ParseAddr(gateway)
		if err != nil || !gw.Is4() {
			return "", fmt.Errorf("ipv4_gateway %q must be an IPv4 address", gateway)
		}
		if !prefix.Contains(gw) {
			return "", fmt.Errorf("ipv4_gateway %s is not in the subnet of %s", gateway, prefix)
		}
		fmt.Fprintf(&b, "    routes:\n      - to: default\n        via: %s\n", gw)
	}

	if len(dns) > 0 {
		addrs := make([]string, 0, len(dns))
		for _, d := range dns {
			ip, err := netip.ParseAddr(d)
			if err != nil {
				return "", fmt.Errorf("dns_servers entry %q is not an IP address", d)
			}
			addrs = append(addrs, ip.String())
		}
		fmt.Fprintf(&b, "    nameservers:\n      addresses: [%s]\n", strings.Join(addrs, ", "))
	}

	return b.String(), nil
}
