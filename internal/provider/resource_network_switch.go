package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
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
	ID                types.Int64  `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Private           types.Bool   `tfsdk:"private"`
	MTU               types.Int64  `tfsdk:"mtu"`
	Ports             types.List   `tfsdk:"ports"`
	BridgeMacMode     types.String `tfsdk:"bridge_mac_mode"`
	BridgeMacObjectID types.Int64  `tfsdk:"bridge_mac_object_id"`
	BridgeMacPort     types.String `tfsdk:"bridge_mac_port"`
}

func (r *NetworkSwitchResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_switch"
}

func (r *NetworkSwitchResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve standard switch (a bridge that VMs and jails attach to). " +
			"Every attribute change recreates the switch. Attaching physical `ports` can interrupt host connectivity, so a `private` switch without ports is the safe choice for isolated guest networks.",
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

	var ports []string
	if !data.Ports.IsNull() {
		resp.Diagnostics.Append(data.Ports.ElementsAs(ctx, &ports, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	id, err := r.client.CreateStandardSwitch(&client.StandardSwitchRequest{
		Name:    data.Name.ValueString(),
		Private: data.Private.ValueBool(),
		MTU:     data.MTU.ValueInt64(),
		Ports:   ports,
		BridgeMac: client.StandardSwitchBridgeMac{
			Mode:        data.BridgeMacMode.ValueString(),
			MacObjectID: data.BridgeMacObjectID.ValueInt64(),
			Port:        data.BridgeMacPort.ValueString(),
		},
	})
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

	data.MTU = types.Int64Value(sw.MTU)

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

	data.Name = types.StringValue(sw.Name)
	data.Private = types.BoolValue(sw.Private)
	data.MTU = types.Int64Value(sw.MTU)
	data.BridgeMacMode = types.StringValue(sw.BridgeMacMode)

	if len(sw.Ports) > 0 || !data.Ports.IsNull() {
		names := make([]string, 0, len(sw.Ports))
		for _, p := range sw.Ports {
			names = append(names, p.Name)
		}
		ports, diags := types.ListValueFrom(ctx, types.StringType, names)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Ports = ports
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Every attribute forces replacement, so Update is never called with a real change.
func (r *NetworkSwitchResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan NetworkSwitchResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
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
