package provider_test

import (
	"strings"
	. "terraform-provider-sylve/internal/provider"
	"testing"
)

func TestNetplanStaticConfig(t *testing.T) {
	got, err := NetplanStaticConfig("enp0s3", "10.10.10.50/24", "10.10.10.1", []string{"1.1.1.1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := "version: 2\nethernets:\n  enp0s3:\n    addresses:\n      - 10.10.10.50/24\n" +
		"    routes:\n      - to: default\n        via: 10.10.10.1\n" +
		"    nameservers:\n      addresses: [1.1.1.1]\n"
	if got != want {
		t.Fatalf("unexpected config:\n%s\nwant:\n%s", got, want)
	}

	for name, tc := range map[string]struct {
		cidr, gateway string
		dns           []string
		wantErr       string
	}{
		"missing prefix":      {cidr: "10.10.10.50", wantErr: "CIDR"},
		"ipv6 address":        {cidr: "fd00::50/64", wantErr: "CIDR"},
		"gateway outside net": {cidr: "10.10.10.50/24", gateway: "10.20.0.1", wantErr: "not in the subnet"},
		"bad dns entry":       {cidr: "10.10.10.50/24", dns: []string{"not-an-ip"}, wantErr: "dns_servers"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := NetplanStaticConfig("enp0s3", tc.cidr, tc.gateway, tc.dns)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}
