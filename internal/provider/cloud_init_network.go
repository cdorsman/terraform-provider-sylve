package provider

import (
	"fmt"
	"net/netip"
	"strings"
)

// netplanStaticConfig renders a cloud-init network-config (version 2, netplan
// format) that gives one interface a static IPv4 address, an optional default
// route and optional DNS servers. The address must be in CIDR form. The gateway
// must lie inside the address's subnet.
func netplanStaticConfig(iface, cidr, gateway string, dns []string) (string, error) {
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
