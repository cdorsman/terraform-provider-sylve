package provider_test

import (
	"strings"
	"terraform-provider-sylve/internal/client"
	. "terraform-provider-sylve/internal/provider"
	"testing"
)

func TestNetplanDHCPConfig(t *testing.T) {
	got := NetplanDHCPConfig("enp0s3")
	want := "version: 2\nethernets:\n  enp0s3:\n    dhcp4: true\n"
	if got != want {
		t.Fatalf("unexpected config:\n%s\nwant:\n%s", got, want)
	}
}

func TestValidateDHCPNetworkConfig(t *testing.T) {
	if err := ValidateDHCPNetworkConfig(NetplanDHCPConfig("enp0s3"), "enp0s3"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	for name, tc := range map[string]struct {
		raw, iface, wantErr string
	}{
		"static address":  {raw: "version: 2\nethernets:\n  enp0s3:\n    addresses: [10.10.10.50/24]\n", iface: "enp0s3", wantErr: "dhcp4"},
		"other interface": {raw: NetplanDHCPConfig("ens3"), iface: "enp0s3", wantErr: "dhcp4"},
		"invalid yaml":    {raw: "ethernets: [", iface: "enp0s3", wantErr: "parsing"},
	} {
		t.Run(name, func(t *testing.T) {
			err := ValidateDHCPNetworkConfig(tc.raw, tc.iface)
			if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
				t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
			}
		})
	}
}

func TestPickFirstSwitch(t *testing.T) {
	switches := []client.StandardSwitch{
		{ID: 9, Name: "wan-b", Private: false},
		{ID: 3, Name: "hostonly", Private: true},
		{ID: 5, Name: "wan-a", Private: false},
	}

	for name, tc := range map[string]struct {
		requested, want, wantErr string
	}{
		"default lowest non-private id": {want: "wan-a"},
		"requested non-private":         {requested: "wan-b", want: "wan-b"},
		"requested private":             {requested: "hostonly", want: "hostonly"},
		"requested missing":             {requested: "nope", wantErr: "does not exist"},
	} {
		t.Run(name, func(t *testing.T) {
			got, err := PickFirstSwitch(switches, tc.requested)
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) {
					t.Fatalf("expected error containing %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v; want %q", got, err, tc.want)
			}
		})
	}

	if _, err := PickFirstSwitch(switches[1:2], ""); err == nil {
		t.Fatal("expected error when no non-private switch exists")
	}
}

func TestFirstVMNetwork(t *testing.T) {
	if FirstVMNetwork(nil) != nil {
		t.Fatal("expected nil without interfaces")
	}
	first := FirstVMNetwork([]client.VMNetwork{{ID: 7}, {ID: 2}, {ID: 4}})
	if first == nil || first.ID != 2 {
		t.Fatalf("expected interface 2, got %+v", first)
	}
}

func TestParseVMIPv4(t *testing.T) {
	network := "version: 2\nethernets:\n  enp0s3:\n    addresses:\n      - 10.10.10.50/24\n" +
		"    routes:\n      - to: default\n        via: 10.10.10.1\n"
	meta := "instance-id: vm-101\nlocal-hostname: web01\n"

	got, err := ParseVMIPv4(network, meta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := VMIPv4{Address: "10.10.10.50", Netmask: "255.255.255.0", Gateway: "10.10.10.1", Hostname: "web01"}
	if got != want {
		t.Fatalf("ParseVMIPv4() = %+v, want %+v", got, want)
	}

	dhcp, err := ParseVMIPv4("", "")
	if err != nil {
		t.Fatalf("unexpected error for empty config: %v", err)
	}
	if dhcp != (VMIPv4{}) {
		t.Fatalf("empty config should give no values, got %+v", dhcp)
	}

	if _, err := ParseVMIPv4("ethernets: [", ""); err == nil {
		t.Fatal("expected an error for invalid network config")
	}
}

func TestGuestIPv4(t *testing.T) {
	info := &client.VMGuestAgentInfo{Interfaces: []client.VMGuestInterface{
		{Name: "lo", IPAddresses: []client.VMGuestIPAddress{{Address: "127.0.0.1", Prefix: 8}}},
		{Name: "ens3", IPAddresses: []client.VMGuestIPAddress{
			{Address: "fe80::1", Prefix: 64},
			{Address: "169.254.10.4", Prefix: 16},
			{Address: "192.168.1.77", Prefix: 24},
		}},
	}}
	addr, mask := GuestIPv4(info)
	if addr != "192.168.1.77" || mask != "255.255.255.0" {
		t.Fatalf("got %q %q", addr, mask)
	}
	if a, m := GuestIPv4(nil); a != "" || m != "" {
		t.Fatalf("nil info: got %q %q", a, m)
	}
}

func TestAddSSHKeysToUserData(t *testing.T) {
	got, err := AddSSHKeysToUserData("", []string{"ssh-ed25519 AAAAone"})
	if err != nil {
		t.Fatalf("empty user data: %v", err)
	}
	if !strings.HasPrefix(got, "#cloud-config\n") || !strings.Contains(got, "ssh-ed25519 AAAAone") {
		t.Fatalf("empty user data: got %q", got)
	}

	existing := "#cloud-config\npackages:\n  - qemu-guest-agent\nssh_authorized_keys:\n  - ssh-ed25519 AAAAold\n"
	got, err = AddSSHKeysToUserData(existing, []string{"ssh-ed25519 AAAAold", " ssh-ed25519 AAAAnew "})
	if err != nil {
		t.Fatalf("merge: %v", err)
	}
	if !strings.Contains(got, "qemu-guest-agent") {
		t.Fatalf("template packages were dropped: %q", got)
	}
	if strings.Count(got, "AAAAold") != 1 || strings.Count(got, "AAAAnew") != 1 {
		t.Fatalf("keys not merged without duplicates: %q", got)
	}

	if _, err := AddSSHKeysToUserData("#!/bin/sh\necho hi\n", []string{"ssh-ed25519 AAAA"}); err == nil {
		t.Fatal("expected an error for a non-cloud-config user data script")
	}
}

func TestValidateSSHPublicKeys(t *testing.T) {
	if err := ValidateSSHPublicKeys([]string{"ssh-ed25519 AAAA"}); err != nil {
		t.Fatalf("valid key rejected: %v", err)
	}
	if err := ValidateSSHPublicKeys([]string{"  "}); err == nil {
		t.Fatal("empty key accepted")
	}
	if err := ValidateSSHPublicKeys([]string{"-----BEGIN OPENSSH PRIVATE KEY-----"}); err == nil {
		t.Fatal("private key accepted")
	}
}
