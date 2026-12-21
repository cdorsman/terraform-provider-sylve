package provider_test

import (
	"context"
	. "terraform-provider-sylve/internal/provider"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

func TestStandardSwitchRequestIncludesVLANPolicy(t *testing.T) {
	ctx := context.Background()
	taggedVLANs, diags := types.ListValueFrom(ctx, types.Int64Type, []int64{30})
	if diags.HasError() {
		t.Fatalf("create tagged VLAN list: %v", diags)
	}
	policies, diags := types.MapValueFrom(
		ctx,
		types.ObjectType{AttrTypes: NetworkSwitchPortVLANPolicyAttrTypes()},
		map[string]NetworkSwitchPortVLANPolicyModel{
			"re0": {
				Mode:         types.StringValue("trunk"),
				UntaggedVLAN: types.Int64Null(),
				TaggedVLANs:  taggedVLANs,
			},
		},
	)
	if diags.HasError() {
		t.Fatalf("create port policies: %v", diags)
	}
	ports, diags := types.ListValueFrom(ctx, types.StringType, []string{"re0"})
	if diags.HasError() {
		t.Fatalf("create ports list: %v", diags)
	}
	defaultAccessVLAN := types.Int64Value(30)

	request, diags := StandardSwitchRequest(ctx, NetworkSwitchResourceModel{
		Name:              types.StringValue("debian-external"),
		Private:           types.BoolValue(false),
		MTU:               types.Int64Value(1500),
		Ports:             ports,
		BridgeMacMode:     types.StringValue("port"),
		BridgeMacPort:     types.StringValue("re0"),
		VLANFiltering:     types.BoolValue(true),
		DefaultAccessVLAN: defaultAccessVLAN,
		PortPolicies:      policies,
		VLAN:              types.Int64Value(0),
	})
	if diags.HasError() {
		t.Fatalf("standardSwitchRequest() diagnostics: %v", diags)
	}

	if !request.VLANFiltering || request.DefaultAccessVLAN == nil || *request.DefaultAccessVLAN != 30 {
		t.Fatalf("VLAN configuration = filtering:%t default:%v, want filtering:true default:30", request.VLANFiltering, request.DefaultAccessVLAN)
	}
	if request.VLAN != 0 {
		t.Fatalf("legacy VLAN = %d, want 0", request.VLAN)
	}
	policy, ok := request.PortPolicies["re0"]
	if !ok || policy.Mode != "trunk" || len(policy.TaggedVLANs) != 1 || policy.TaggedVLANs[0] != 30 {
		t.Fatalf("re0 VLAN policy = %+v, want trunk tagged VLAN 30", policy)
	}
}

func TestStandardSwitchRequestIncludesLegacyVLAN(t *testing.T) {
	request, diags := StandardSwitchRequest(context.Background(), NetworkSwitchResourceModel{
		Name:               types.StringValue("debian-external"),
		Private:            types.BoolValue(false),
		MTU:                types.Int64Value(1500),
		BridgeMacMode:      types.StringValue("port"),
		BridgeMacPort:      types.StringValue("re0"),
		VLAN:               types.Int64Value(30),
		ConfirmRCConflicts: types.BoolValue(true),
	})
	if diags.HasError() {
		t.Fatalf("standardSwitchRequest() diagnostics: %v", diags)
	}
	if request.VLAN != 30 || request.VLANFiltering {
		t.Fatalf("legacy VLAN request = vlan:%d filtering:%t, want vlan:30 filtering:false", request.VLAN, request.VLANFiltering)
	}
	if !request.ConfirmRCConflicts {
		t.Fatal("expected rc.conf conflicts to be explicitly confirmed")
	}
}

func TestStandardSwitchVLANConfigMismatchIsDetected(t *testing.T) {
	request := &client.StandardSwitchRequest{VLAN: 30}
	if StandardSwitchVLANConfigMatches(&client.StandardSwitch{VLAN: 0}, request) {
		t.Fatal("standardSwitchVLANConfigMatches() accepted an unapplied VLAN")
	}
	if !StandardSwitchVLANConfigMatches(&client.StandardSwitch{VLAN: 30}, request) {
		t.Fatal("standardSwitchVLANConfigMatches() rejected the applied VLAN")
	}
}
