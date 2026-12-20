package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &VMNetworkInterfaceResource{}
	_ resource.ResourceWithConfigure   = &VMNetworkInterfaceResource{}
	_ resource.ResourceWithImportState = &VMNetworkInterfaceResource{}
)

func NewVMNetworkInterfaceResource() resource.Resource {
	return &VMNetworkInterfaceResource{}
}

type VMNetworkInterfaceResource struct {
	client *client.Client
}

type VMNetworkInterfaceResourceModel struct {
	VMRID      types.Int64  `tfsdk:"vm_rid"`
	ID         types.Int64  `tfsdk:"id"`
	SwitchName types.String `tfsdk:"switch_name"`
	Emulation  types.String `tfsdk:"emulation"`
	MacID      types.Int64  `tfsdk:"mac_id"`
	Enabled    types.Bool   `tfsdk:"enabled"`
}

func (r *VMNetworkInterfaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_network_interface"
}

func (r *VMNetworkInterfaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a network interface attached to a Sylve virtual machine. The VM must be shut off to attach, update, or detach an interface.",
		Attributes: map[string]schema.Attribute{
			"vm_rid": schema.Int64Attribute{
				MarkdownDescription: "RID of the VM that owns this interface. Changing it recreates the attachment.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"id": schema.Int64Attribute{
				MarkdownDescription: "Sylve network attachment ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"switch_name": schema.StringAttribute{
				MarkdownDescription: "Name of the standard switch to attach the interface to.",
				Required:            true,
			},
			"emulation": schema.StringAttribute{
				MarkdownDescription: "Network adapter emulation type: `virtio` or `e1000`.",
				Required:            true,
			},
			"mac_id": schema.Int64Attribute{
				MarkdownDescription: "Optional ID of a Sylve MAC network object. Changing it recreates the attachment.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the network interface is enabled. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
		},
	}
}

func (r *VMNetworkInterfaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VMNetworkInterfaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMNetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var macID int64
	if !data.MacID.IsNull() {
		macID = data.MacID.ValueInt64()
	}

	network, err := r.client.AttachVMNetwork(uint(data.VMRID.ValueInt64()), &client.VMNetworkCreateRequest{
		Emulation:  data.Emulation.ValueString(),
		SwitchName: data.SwitchName.ValueString(),
		MacID:      macID,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error attaching VM network interface", err.Error())
		return
	}
	if network.ID < 1 {
		resp.Diagnostics.AddError("Invalid VM network interface response", "Sylve returned an invalid network attachment ID.")
		return
	}

	data.ID = types.Int64Value(network.ID)

	if !data.Enabled.ValueBool() {
		enabled := false
		if _, err := r.client.UpdateVMNetwork(uint(data.VMRID.ValueInt64()), network.ID, &client.VMNetworkUpdateRequest{
			Enabled: &enabled,
		}); err != nil {
			detachErr := r.client.DetachVMNetwork(uint(data.VMRID.ValueInt64()), network.ID)
			if detachErr != nil {
				resp.Diagnostics.AddError(
					"Error configuring VM network interface",
					fmt.Sprintf("Could not disable the new interface: %v. Cleanup also failed: %v.", err, detachErr),
				)
				return
			}
			resp.Diagnostics.AddError("Error configuring VM network interface", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMNetworkInterfaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMNetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vm, err := r.client.GetVM(uint(data.VMRID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM network interface", err.Error())
		return
	}

	for _, network := range vm.Networks {
		if network.ID != data.ID.ValueInt64() {
			continue
		}

		data.SwitchName = types.StringValue(network.EffectiveSwitchName())
		data.Emulation = types.StringValue(network.Emulation)
		data.Enabled = types.BoolValue(network.Enabled)
		if !data.MacID.IsNull() && network.MacID != nil {
			data.MacID = types.Int64Value(*network.MacID)
		}

		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *VMNetworkInterfaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan VMNetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	enabled := plan.Enabled.ValueBool()
	if _, err := r.client.UpdateVMNetwork(uint(plan.VMRID.ValueInt64()), plan.ID.ValueInt64(), &client.VMNetworkUpdateRequest{
		SwitchName: plan.SwitchName.ValueString(),
		Emulation:  plan.Emulation.ValueString(),
		Enabled:    &enabled,
	}); err != nil {
		resp.Diagnostics.AddError("Error updating VM network interface", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMNetworkInterfaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMNetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DetachVMNetwork(uint(data.VMRID.ValueInt64()), data.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error detaching VM network interface", err.Error())
	}
}

func (r *VMNetworkInterfaceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid VM network interface ID", "Expected an ID in the format <vm_rid>/<network_id>.")
		return
	}

	vmRID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid VM RID", fmt.Sprintf("Expected a numeric VM RID, got %q.", parts[0]))
		return
	}

	networkID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid network attachment ID", fmt.Sprintf("Expected a numeric network ID, got %q.", parts[1]))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vm_rid"), vmRID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), networkID)...)
}
