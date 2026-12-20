package provider

import (
	"context"
	"fmt"
	"sort"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &NetworkSwitchResource{}
	_ resource.ResourceWithConfigure   = &NetworkSwitchResource{}
	_ resource.ResourceWithImportState = &NetworkSwitchResource{}
)

func NewNetworkSwitchResource() resource.Resource {
	return &NetworkSwitchResource{}
}

type NetworkSwitchResource struct {
	client *client.Client
}

type NetworkSwitchResourceModel struct {
	ID                 types.Int64  `tfsdk:"id"`
	Name               types.String `tfsdk:"name"`
	Private            types.Bool   `tfsdk:"private"`
	MTU                types.Int64  `tfsdk:"mtu"`
	Ports              types.List   `tfsdk:"ports"`
	BridgeMacMode      types.String `tfsdk:"bridge_mac_mode"`
	BridgeMacObjectID  types.Int64  `tfsdk:"bridge_mac_object_id"`
	BridgeMacPort      types.String `tfsdk:"bridge_mac_port"`
	VLANFiltering      types.Bool   `tfsdk:"vlan_filtering"`
	DefaultAccessVLAN  types.Int64  `tfsdk:"default_access_vlan"`
	HostVLAN           types.Int64  `tfsdk:"host_vlan"`
	PortPolicies       types.Map    `tfsdk:"port_policies"`
	VLAN               types.Int64  `tfsdk:"vlan"`
	ConfirmRCConflicts types.Bool   `tfsdk:"confirm_rc_conflicts"`
	Network4Manual     types.String `tfsdk:"network4_manual"`
	Gateway4Manual     types.String `tfsdk:"gateway4_manual"`
	DefaultRoute       types.Bool   `tfsdk:"default_route"`
	ConfirmHostL3      types.Bool   `tfsdk:"confirm_host_layer3_removal"`
}

type NetworkSwitchPortVLANPolicyModel struct {
	Mode         types.String `tfsdk:"mode"`
	UntaggedVLAN types.Int64  `tfsdk:"untagged_vlan"`
	TaggedVLANs  types.List   `tfsdk:"tagged_vlans"`
}

func (r *NetworkSwitchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_switch"
}

func (r *NetworkSwitchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve standard switch (a bridge that VMs and jails attach to). " +
			"Attaching physical `ports` can interrupt host connectivity. VLAN-filtering changes may recreate the bridge and require all guest interfaces to be detached.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric ID of the switch.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The switch name, which VMs and jails reference as `switch_name`.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"private": schema.BoolAttribute{
				MarkdownDescription: "Whether the switch is private (no uplink to the host network). Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"mtu": schema.Int64Attribute{
				MarkdownDescription: "The MTU of the switch. Defaults to the Sylve default (1500).",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
					int64planmodifier.UseStateForUnknown(),
				},
			},
			"ports": schema.ListAttribute{
				MarkdownDescription: "Physical interfaces to bridge into the switch.",
				ElementType:         types.StringType,
				Optional:            true,
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
			"bridge_mac_mode": schema.StringAttribute{
				MarkdownDescription: "Where the bridge MAC address comes from: `object` (a `Mac` network object) or `port` (taken from one of the `ports`).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"bridge_mac_object_id": schema.Int64Attribute{
				MarkdownDescription: "ID of a `Mac` network object. Required when `bridge_mac_mode` is `object`.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"bridge_mac_port": schema.StringAttribute{
				MarkdownDescription: "Port to take the MAC from. Required when `bridge_mac_mode` is `port`.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"vlan_filtering": schema.BoolAttribute{
				MarkdownDescription: "Enable VLAN-aware bridge filtering. Requires host support; changing this mode requires guest interfaces to be detached.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"default_access_vlan": schema.Int64Attribute{
				MarkdownDescription: "VLAN assigned to guest ports that do not have an explicit port policy when VLAN filtering is enabled.",
				Optional:            true,
			},
			"host_vlan": schema.Int64Attribute{
				MarkdownDescription: "Optional VLAN interface for host traffic on this switch. Configuring it changes host networking.",
				Optional:            true,
			},
			"vlan": schema.Int64Attribute{
				MarkdownDescription: "Legacy VLAN tag applied to physical switch ports. Sylve bridges the tagged subinterface, which may remove host IP configuration from that interface.",
				Optional:            true,
				Computed:            true,
				Default:             int64default.StaticInt64(0),
			},
			"confirm_rc_conflicts": schema.BoolAttribute{
				MarkdownDescription: "Confirm detected rc.conf conflicts when Sylve changes physical switch port ownership. Use only after reviewing the reported conflicts.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"network4_manual": schema.StringAttribute{
				MarkdownDescription: "Host IPv4 address in CIDR form, for example `192.168.30.40/24`. Sylve assigns it to the host interface of the switch (`host_vlan` when VLAN filtering is enabled).",
				Optional:            true,
			},
			"gateway4_manual": schema.StringAttribute{
				MarkdownDescription: "IPv4 gateway for the host interface, for example `192.168.30.1`.",
				Optional:            true,
			},
			"default_route": schema.BoolAttribute{
				MarkdownDescription: "Whether Sylve owns the IPv4 default route through `gateway4_manual`. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"confirm_host_layer3_removal": schema.BoolAttribute{
				MarkdownDescription: "Confirm removal of host IP configuration from a physical interface that Sylve bridges. Use only after reviewing the change.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"port_policies": schema.MapNestedAttribute{
				MarkdownDescription: "VLAN policy per bridge port. For example, configure the physical uplink as a trunk and set the guest default access VLAN.",
				Optional:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"mode": schema.StringAttribute{
							MarkdownDescription: "`access` or `trunk`.",
							Required:            true,
						},
						"untagged_vlan": schema.Int64Attribute{
							MarkdownDescription: "Untagged/native VLAN for an access port or trunk.",
							Optional:            true,
						},
						"tagged_vlans": schema.ListAttribute{
							MarkdownDescription: "Tagged VLAN IDs allowed on a trunk port.",
							ElementType:         types.Int64Type,
							Optional:            true,
						},
					},
				},
			},
		},
	}
}

func (r *NetworkSwitchResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = c
}

func (r *NetworkSwitchResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NetworkSwitchResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	switchRequest, diagnostics := standardSwitchRequest(ctx, data)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := r.client.CreateStandardSwitch(switchRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error creating switch", err.Error())
		return
	}

	data.ID = types.Int64Value(id)

	sw, err := r.client.GetStandardSwitch(id)
	if err != nil || sw == nil {
		resp.Diagnostics.AddError("Error reading switch after creation", fmt.Sprintf("%v", err))
		return
	}
	if !standardSwitchVLANConfigMatches(sw, switchRequest) {
		resp.Diagnostics.AddError("Switch VLAN configuration mismatch", "Sylve did not apply the requested VLAN settings.")
		return
	}

	r.setSwitchState(ctx, &data, sw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkSwitchResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NetworkSwitchResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	sw, err := r.client.GetStandardSwitch(data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading switch", err.Error())
		return
	}
	if sw == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.setSwitchState(ctx, &data, sw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkSwitchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan NetworkSwitchResourceModel
 
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	switchRequest, diagnostics := standardSwitchRequest(ctx, plan)
	resp.Diagnostics.Append(diagnostics...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.UpdateStandardSwitch(plan.ID.ValueInt64(), switchRequest); err != nil {
		resp.Diagnostics.AddError("Error updating switch", err.Error())
		return
	}
	sw, err := r.client.GetStandardSwitch(plan.ID.ValueInt64())
	if err != nil || sw == nil {
		resp.Diagnostics.AddError("Error reading switch after update", fmt.Sprintf("%v", err))
		return
	}
	if !standardSwitchVLANConfigMatches(sw, switchRequest) {
		resp.Diagnostics.AddError("Switch VLAN configuration mismatch", "Sylve did not apply the requested VLAN settings.")
		return
	}
	r.setSwitchState(ctx, &plan, sw, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NetworkSwitchResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NetworkSwitchResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteStandardSwitch(data.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting switch", err.Error())
	}
}

func (r *NetworkSwitchResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid switch ID", fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func standardSwitchRequest(ctx context.Context, data NetworkSwitchResourceModel) (*client.StandardSwitchRequest, diag.Diagnostics) {
	var diagnostics diag.Diagnostics
	var ports []string
	if !data.Ports.IsNull() && !data.Ports.IsUnknown() {
		diagnostics.Append(data.Ports.ElementsAs(ctx, &ports, false)...)
	}

	policies := make(map[string]client.StandardSwitchPortVLANPolicy)
	if !data.PortPolicies.IsNull() && !data.PortPolicies.IsUnknown() {
		var models map[string]NetworkSwitchPortVLANPolicyModel
		diagnostics.Append(data.PortPolicies.ElementsAs(ctx, &models, false)...)
		for name, policy := range models {
			converted := client.StandardSwitchPortVLANPolicy{
				Mode: policy.Mode.ValueString(),
			}
			if !policy.UntaggedVLAN.IsNull() && !policy.UntaggedVLAN.IsUnknown() {
				value := policy.UntaggedVLAN.ValueInt64()
				converted.UntaggedVLAN = &value
			}
			if !policy.TaggedVLANs.IsNull() && !policy.TaggedVLANs.IsUnknown() {
				var tagged []int64
				diagnostics.Append(policy.TaggedVLANs.ElementsAs(ctx, &tagged, false)...)
				converted.TaggedVLANs = tagged
			}
			policies[name] = converted
		}
	}
	if diagnostics.HasError() {
		return nil, diagnostics
	}
	if len(policies) == 0 {
		policies = nil
	}

	return &client.StandardSwitchRequest{
		Name:                     data.Name.ValueString(),
		Private:                  data.Private.ValueBool(),
		MTU:                      data.MTU.ValueInt64(),
		Ports:                    ports,
		VLANFiltering:            data.VLANFiltering.ValueBool(),
		DefaultAccessVLAN:        optionalInt64Pointer(data.DefaultAccessVLAN),
		HostVLAN:                 optionalInt64Pointer(data.HostVLAN),
		PortPolicies:             policies,
		VLAN:                     data.VLAN.ValueInt64(),
		ConfirmRCConflicts:       data.ConfirmRCConflicts.ValueBool(),
		Network4Manual:           data.Network4Manual.ValueString(),
		Gateway4Manual:           data.Gateway4Manual.ValueString(),
		DefaultRoute:             data.DefaultRoute.ValueBool(),
		ConfirmHostLayer3Removal: data.ConfirmHostL3.ValueBool(),
		BridgeMac: client.StandardSwitchBridgeMac{
			Mode:        data.BridgeMacMode.ValueString(),
			MacObjectID: data.BridgeMacObjectID.ValueInt64(),
			Port:        data.BridgeMacPort.ValueString(),
		},
	}, diagnostics
}

func (r *NetworkSwitchResource) setSwitchState(
	ctx context.Context,
	data *NetworkSwitchResourceModel,
	sw *client.StandardSwitch,
	diagnostics *diag.Diagnostics,
) {
	data.Name = types.StringValue(sw.Name)
	data.Private = types.BoolValue(sw.Private)
	data.MTU = types.Int64Value(sw.MTU)
	data.BridgeMacMode = types.StringValue(sw.BridgeMacMode)
	data.VLAN = types.Int64Value(sw.VLAN)
	data.VLANFiltering = types.BoolValue(sw.VLANFiltering)
	data.DefaultAccessVLAN = int64ValueOrNull(sw.DefaultAccessVLAN)
	data.HostVLAN = int64ValueOrNull(sw.HostVLAN)

	names := make([]string, 0, len(sw.Ports))
	policies := make(map[string]NetworkSwitchPortVLANPolicyModel, len(sw.Ports))
	for _, port := range sw.Ports {
		names = append(names, port.Name)
		if port.VLANPolicy.Mode == "" {
			continue
		}
		tagged, diags := types.ListValueFrom(ctx, types.Int64Type, port.VLANPolicy.TaggedVLANs)
		diagnostics.Append(diags...)
		policies[port.Name] = NetworkSwitchPortVLANPolicyModel{
			Mode:         types.StringValue(port.VLANPolicy.Mode),
			UntaggedVLAN: int64ValueOrNull(port.VLANPolicy.UntaggedVLAN),
			TaggedVLANs:  tagged,
		}
	}
	ports, diags := types.ListValueFrom(ctx, types.StringType, names)
	diagnostics.Append(diags...)
	data.Ports = ports

	if len(policies) == 0 {
		data.PortPolicies = types.MapNull(types.ObjectType{AttrTypes: networkSwitchPortVLANPolicyAttrTypes()})
		return
	}
	policyMap, diags := types.MapValueFrom(
		ctx,
		types.ObjectType{AttrTypes: networkSwitchPortVLANPolicyAttrTypes()},
		policies,
	)
	diagnostics.Append(diags...)
	data.PortPolicies = policyMap
}

func networkSwitchPortVLANPolicyAttrTypes() map[string]attr.Type {
	return map[string]attr.Type{
		"mode":          types.StringType,
		"untagged_vlan": types.Int64Type,
		"tagged_vlans":  types.ListType{ElemType: types.Int64Type},
	}
}

func optionalInt64Pointer(value types.Int64) *int64 {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	result := value.ValueInt64()
	return &result
}

func int64ValueOrNull(value *int64) types.Int64 {
	if value == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*value)
}

func standardSwitchVLANConfigMatches(sw *client.StandardSwitch, request *client.StandardSwitchRequest) bool {
	if sw == nil || request == nil ||
		sw.VLAN != request.VLAN ||
		sw.VLANFiltering != request.VLANFiltering ||
		!equalInt64Pointers(sw.DefaultAccessVLAN, request.DefaultAccessVLAN) ||
		!equalInt64Pointers(sw.HostVLAN, request.HostVLAN) {
		return false
	}

	actualPolicies := make(map[string]client.StandardSwitchPortVLANPolicy)
	for _, port := range sw.Ports {
		if port.VLANPolicy.Mode != "" {
			actualPolicies[port.Name] = port.VLANPolicy
		}
	}
	if len(actualPolicies) != len(request.PortPolicies) {
		return false
	}
	for name, expected := range request.PortPolicies {
		actual, ok := actualPolicies[name]
		if !ok ||
			actual.Mode != expected.Mode ||
			!equalInt64Pointers(actual.UntaggedVLAN, expected.UntaggedVLAN) ||
			!equalInt64Slices(actual.TaggedVLANs, expected.TaggedVLANs) {
			return false
		}
	}
	return true
}

func equalInt64Pointers(left, right *int64) bool {
	if left == nil || right == nil {
		return left == nil && right == nil
	}
	return *left == *right
}

func equalInt64Slices(left, right []int64) bool {
	if len(left) != len(right) {
		return false
	}
	left = append([]int64(nil), left...)
	right = append([]int64(nil), right...)
	sort.Slice(left, func(i, j int) bool { return left[i] < left[j] })
	sort.Slice(right, func(i, j int) bool { return right[i] < right[j] })
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}
