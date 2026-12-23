package provider

import (
	"context"
	"fmt"
	"net"
	"net/netip"
	"sort"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"gopkg.in/yaml.v3"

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

// VMIPv4 is the static IPv4 configuration described by a VM's cloud-init data.
// Empty fields mean the VM has no static configuration, for example when it gets
// its address from DHCP.
type VMIPv4 struct {
	Address  string
	Netmask  string
	Gateway  string
	Hostname string
}

// ParseVMIPv4 reads the first static IPv4 address and its default gateway from a
// netplan network-config, and the local-hostname from cloud-init meta-data. The
// gateway comes from a default route, or from the legacy gateway4 key.
func ParseVMIPv4(networkConfig, metaData string) (VMIPv4, error) {
	var out VMIPv4

	if strings.TrimSpace(networkConfig) != "" {
		var netplan struct {
			Ethernets map[string]struct {
				Addresses []string `yaml:"addresses"`
				Gateway4  string   `yaml:"gateway4"`
				Routes    []struct {
					To  string `yaml:"to"`
					Via string `yaml:"via"`
				} `yaml:"routes"`
			} `yaml:"ethernets"`
		}
		if err := yaml.Unmarshal([]byte(networkConfig), &netplan); err != nil {
			return out, fmt.Errorf("error parsing network config: %w", err)
		}

		names := make([]string, 0, len(netplan.Ethernets))
		for name := range netplan.Ethernets {
			names = append(names, name)
		}
		sort.Strings(names)

	ifaces:
		for _, name := range names {
			iface := netplan.Ethernets[name]
			for _, address := range iface.Addresses {
				prefix, err := netip.ParsePrefix(address)
				if err != nil || !prefix.Addr().Is4() {
					continue
				}
				out.Address = prefix.Addr().String()
				out.Netmask = net.IP(net.CIDRMask(prefix.Bits(), 32)).String()
				out.Gateway = iface.Gateway4
				for _, route := range iface.Routes {
					if route.To == "default" || route.To == "0.0.0.0/0" {
						out.Gateway = route.Via
					}
				}
				break ifaces
			}
		}
	}

	if strings.TrimSpace(metaData) != "" {
		var meta map[string]any
		if err := yaml.Unmarshal([]byte(metaData), &meta); err != nil {
			return out, fmt.Errorf("error parsing cloud-init meta-data: %w", err)
		}
		if hostname, ok := meta["local-hostname"].(string); ok {
			out.Hostname = hostname
		}
	}

	return out, nil
}

// GuestIPv4 returns the first global IPv4 address that the guest agent reports, with
// its dotted netmask. Loopback and link-local addresses are skipped. Empty strings
// mean the guest reports no such address.
func GuestIPv4(info *client.VMGuestAgentInfo) (address, netmask string) {
	if info == nil {
		return "", ""
	}
	for _, iface := range info.Interfaces {
		for _, addr := range iface.IPAddresses {
			ip, err := netip.ParseAddr(addr.Address)
			if err != nil || !ip.Is4() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
				continue
			}
			if addr.Prefix < 0 || addr.Prefix > 32 {
				return ip.String(), ""
			}
			return ip.String(), net.IP(net.CIDRMask(addr.Prefix, 32)).String()
		}
	}
	return "", ""
}

// nullableString returns a null value for an empty string, so unset settings show as null.
func nullableString(value string) types.String {
	if value == "" {
		return types.StringNull()
	}
	return types.StringValue(value)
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

// ValidateSSHPublicKeys checks that every entry is a non-empty public key. Private
// keys are rejected so they cannot end up in the template or in Sylve's settings.
func ValidateSSHPublicKeys(keys []string) error {
	for i, key := range keys {
		trimmed := strings.TrimSpace(key)
		if trimmed == "" {
			return fmt.Errorf("ssh_public_keys[%d] is empty", i)
		}
		if strings.Contains(trimmed, "PRIVATE KEY") {
			return fmt.Errorf("ssh_public_keys[%d] looks like a private key; only public keys may be used", i)
		}
	}
	return nil
}

// AddSSHKeysToUserData adds keys to the top-level ssh_authorized_keys of a
// cloud-config document. Existing entries are kept and duplicates are skipped.
func AddSSHKeysToUserData(userData string, keys []string) (string, error) {
	doc := map[string]any{}
	if strings.TrimSpace(userData) != "" {
		if err := yaml.Unmarshal([]byte(userData), &doc); err != nil {
			return "", fmt.Errorf("existing cloud-init user data is not a cloud-config YAML mapping: %w", err)
		}
		if doc == nil {
			doc = map[string]any{}
		}
	}

	var result []string
	seen := make(map[string]bool)
	if raw, ok := doc["ssh_authorized_keys"]; ok {
		list, ok := raw.([]any)
		if !ok {
			return "", fmt.Errorf("ssh_authorized_keys in the cloud-init user data must be a list")
		}
		for _, item := range list {
			key, ok := item.(string)
			if !ok {
				return "", fmt.Errorf("ssh_authorized_keys in the cloud-init user data must contain only strings")
			}
			if !seen[key] {
				seen[key] = true
				result = append(result, key)
			}
		}
	}
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if !seen[key] {
			seen[key] = true
			result = append(result, key)
		}
	}

	doc["ssh_authorized_keys"] = result
	out, err := yaml.Marshal(doc)
	if err != nil {
		return "", fmt.Errorf("marshal cloud-init user data: %w", err)
	}
	return "#cloud-config\n" + string(out), nil
}

func isKnownString(value types.String) bool {
	return !value.IsNull() && !value.IsUnknown()
}

// NetplanDHCPConfig renders a cloud-init network-config (netplan version 2) that
// gets the IPv4 address of one interface from DHCP.
func NetplanDHCPConfig(iface string) string {
	return fmt.Sprintf("version: 2\nethernets:\n  %s:\n    dhcp4: true\n", iface)
}

// ValidateDHCPNetworkConfig checks that a raw netplan network-config gives iface
// DHCPv4, so the first interface never gets a static address.
func ValidateDHCPNetworkConfig(raw, iface string) error {
	var netplan struct {
		Ethernets map[string]struct {
			DHCP4 bool `yaml:"dhcp4"`
		} `yaml:"ethernets"`
	}
	if err := yaml.Unmarshal([]byte(raw), &netplan); err != nil {
		return fmt.Errorf("error parsing cloud_init_network_config: %w", err)
	}
	if eth, ok := netplan.Ethernets[iface]; !ok || !eth.DHCP4 {
		return fmt.Errorf("cloud_init_network_config must set dhcp4: true for interface %q; the first interface must use DHCP", iface)
	}
	return nil
}

// PickFirstSwitch returns the name of the standard switch for the first VM
// interface. A requested name must exist and may be any switch type. When no
// name is requested, the non-private (uplink-backed) switch with the lowest ID
// is used, so the VM is reachable on the LAN.
func PickFirstSwitch(switches []client.StandardSwitch, requested string) (string, error) {
	if requested != "" {
		for _, sw := range switches {
			if sw.Name == requested {
				return sw.Name, nil
			}
		}
		return "", fmt.Errorf("switch %q does not exist", requested)
	}

	var best *client.StandardSwitch
	for i := range switches {
		sw := &switches[i]
		if !sw.Private && (best == nil || sw.ID < best.ID) {
			best = sw
		}
	}
	if best == nil {
		return "", fmt.Errorf("no non-private standard switch exists; set switch_name to a switch that has an uplink")
	}
	return best.Name, nil
}

// FirstVMNetwork returns the VM's first interface, the one with the lowest ID, or nil.
func FirstVMNetwork(networks []client.VMNetwork) *client.VMNetwork {
	var first *client.VMNetwork
	for i := range networks {
		n := &networks[i]
		if first == nil || n.ID < first.ID {
			first = n
		}
	}
	return first
}
