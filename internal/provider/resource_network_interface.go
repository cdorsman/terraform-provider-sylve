package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &NetworkInterfaceResource{}
	_ resource.ResourceWithConfigure = &NetworkInterfaceResource{}
)

func NewNetworkInterfaceResource() resource.Resource {
	return &NetworkInterfaceResource{}
}

type NetworkInterfaceResource struct {
	client *client.Client
}

type NetworkInterfaceResourceModel struct {
	Name      types.String `tfsdk:"name"`
	IPAddress types.String `tfsdk:"ip_address"`
	Netmask   types.String `tfsdk:"netmask"`
	Gateway   types.String `tfsdk:"gateway"`
	MTU       types.Int32  `tfsdk:"mtu"`
	Status    types.String `tfsdk:"status"`
	Type      types.String `tfsdk:"type"`
}

func (r *NetworkInterfaceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_interface"
}

func (r *NetworkInterfaceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages network interface configuration on Sylve.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the network interface (e.g., em0, re0).",
				Required:            true,
			},
			"ip_address": schema.StringAttribute{
				MarkdownDescription: "The IPv4 address for the interface.",
				Optional:            true,
			},
			"netmask": schema.StringAttribute{
				MarkdownDescription: "The netmask for the interface.",
				Optional:            true,
			},
			"gateway": schema.StringAttribute{
				MarkdownDescription: "The default gateway for the interface.",
				Optional:            true,
			},
			"mtu": schema.Int32Attribute{
				MarkdownDescription: "The Maximum Transmission Unit size for the interface.",
				Optional:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "The current status of the interface (read-only).",
				Computed:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The type of interface (e.g., ethernet, loopback) (read-only).",
				Computed:            true,
			},
		},
	}
}

func (r *NetworkInterfaceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Resource Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	r.client = client
}

func (r *NetworkInterfaceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := &client.NetworkInterfaceUpdateRequest{
		IPAddress: data.IPAddress.ValueString(),
		Netmask:   data.Netmask.ValueString(),
		Gateway:   data.Gateway.ValueString(),
	}

	if !data.MTU.IsNull() {
		updateReq.MTU = data.MTU.ValueInt32()
	}

	iface, err := r.client.UpdateNetworkInterface(data.Name.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Error configuring network interface", err.Error())
		return
	}

	data.IPAddress = types.StringValue(iface.IPAddress)
	data.Netmask = types.StringValue(iface.Netmask)
	data.Gateway = types.StringValue(iface.Gateway)
	data.MTU = types.Int32Value(iface.MTU)
	data.Status = types.StringValue(iface.Status)
	data.Type = types.StringValue(iface.Type)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkInterfaceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	iface, err := r.client.GetNetworkInterface(data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading network interface", err.Error())
		return
	}

	data.IPAddress = types.StringValue(iface.IPAddress)
	data.Netmask = types.StringValue(iface.Netmask)
	data.Gateway = types.StringValue(iface.Gateway)
	data.MTU = types.Int32Value(iface.MTU)
	data.Status = types.StringValue(iface.Status)
	data.Type = types.StringValue(iface.Type)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkInterfaceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data NetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := &client.NetworkInterfaceUpdateRequest{
		IPAddress: data.IPAddress.ValueString(),
		Netmask:   data.Netmask.ValueString(),
		Gateway:   data.Gateway.ValueString(),
	}

	if !data.MTU.IsNull() {
		updateReq.MTU = data.MTU.ValueInt32()
	}

	iface, err := r.client.UpdateNetworkInterface(data.Name.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Error updating network interface", err.Error())
		return
	}

	data.IPAddress = types.StringValue(iface.IPAddress)
	data.Netmask = types.StringValue(iface.Netmask)
	data.Gateway = types.StringValue(iface.Gateway)
	data.MTU = types.Int32Value(iface.MTU)
	data.Status = types.StringValue(iface.Status)
	data.Type = types.StringValue(iface.Type)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkInterfaceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Network interfaces cannot really be deleted, just reset to unconfigured state
	var data NetworkInterfaceResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updateReq := &client.NetworkInterfaceUpdateRequest{}

	_, err := r.client.UpdateNetworkInterface(data.Name.ValueString(), updateReq)
	if err != nil {
		resp.Diagnostics.AddError("Error resetting network interface", err.Error())
		return
	}
}
