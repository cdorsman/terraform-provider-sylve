package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                   = &DHCPStaticLeaseResource{}
	_ resource.ResourceWithConfigure      = &DHCPStaticLeaseResource{}
	_ resource.ResourceWithImportState    = &DHCPStaticLeaseResource{}
	_ resource.ResourceWithValidateConfig = &DHCPStaticLeaseResource{}
)

func NewDHCPStaticLeaseResource() resource.Resource {
	return &DHCPStaticLeaseResource{}
}

// DHCPStaticLeaseResource pins a fixed address to a MAC address or DUID.
type DHCPStaticLeaseResource struct {
	client *client.Client
}

type DHCPStaticLeaseResourceModel struct {
	ID          types.Int64  `tfsdk:"id"`
	DHCPRangeID types.Int64  `tfsdk:"dhcp_range_id"`
	IP          types.String `tfsdk:"ip"`
	IPObjectID  types.Int64  `tfsdk:"ip_object_id"`
	MAC         types.String `tfsdk:"mac"`
	MACObjectID types.Int64  `tfsdk:"mac_object_id"`
	DUID        types.String `tfsdk:"duid"`
	Hostname    types.String `tfsdk:"hostname"`
	Comments    types.String `tfsdk:"comments"`
}

func (r *DHCPStaticLeaseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_static_lease"
}

func (r *DHCPStaticLeaseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a static DHCP lease: a fixed address handed out to one MAC address or DUID within a `sylve_dhcp_range`. " +
			"Set either `mac` or `duid`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric ID of the static lease.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"dhcp_range_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the `sylve_dhcp_range` the address belongs to.",
				Required:            true,
			},
			"ip": schema.StringAttribute{
				MarkdownDescription: "The fixed IP address. It must fall within the family of the range. Set either `ip` or `ip_object_id`.",
				Optional:            true,
			},
			"ip_object_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of a `Host` `sylve_network_object` holding the fixed address. Set either `ip` or `ip_object_id`.",
				Optional:            true,
			},
			"mac": schema.StringAttribute{
				MarkdownDescription: "The MAC address of the client. Set either `mac` or `mac_object_id`.",
				Optional:            true,
			},
			"mac_object_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of a `Mac` `sylve_network_object` holding the client's MAC address. Set either `mac` or `mac_object_id`.",
				Optional:            true,
			},
			"duid": schema.StringAttribute{
				MarkdownDescription: "The DHCPv6 DUID of the client.",
				Optional:            true,
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "The hostname to register for the client.",
				Required:            true,
			},
			"comments": schema.StringAttribute{
				MarkdownDescription: "Free-form comments. Defaults to an empty string.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
		},
	}
}

func (r *DHCPStaticLeaseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// ValidateConfig requires exactly one of ip or ip_object_id, and at most one of mac or mac_object_id.
func (r *DHCPStaticLeaseResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data DHCPStaticLeaseResourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if data.IP.IsUnknown() || data.IPObjectID.IsUnknown() || data.MAC.IsUnknown() || data.MACObjectID.IsUnknown() {
		return
	}

	if data.IP.IsNull() == data.IPObjectID.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("ip"),
			"Invalid DHCP static lease address",
			"Set exactly one of `ip` or `ip_object_id`.",
		)
	}
	if !data.MAC.IsNull() && !data.MACObjectID.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("mac"),
			"Invalid DHCP static lease MAC",
			"Set at most one of `mac` or `mac_object_id`.",
		)
	}
}

func dhcpStaticLeaseRequest(data *DHCPStaticLeaseResourceModel) *client.DHCPStaticLeaseRequest {
	req := &client.DHCPStaticLeaseRequest{
		Hostname:    data.Hostname.ValueString(),
		Comments:    data.Comments.ValueString(),
		IPRaw:       data.IP.ValueString(),
		MACRaw:      data.MAC.ValueString(),
		DUIDRaw:     data.DUID.ValueString(),
		DHCPRangeID: uint(data.DHCPRangeID.ValueInt64()),
	}
	if !data.IPObjectID.IsNull() && !data.IPObjectID.IsUnknown() {
		id := uint(data.IPObjectID.ValueInt64())
		req.IPObjectID = &id
	}
	if !data.MACObjectID.IsNull() && !data.MACObjectID.IsUnknown() {
		id := uint(data.MACObjectID.ValueInt64())
		req.MACObjectID = &id
	}
	return req
}

func (r *DHCPStaticLeaseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DHCPStaticLeaseResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := r.client.CreateDHCPStaticLease(dhcpStaticLeaseRequest(&data))
	if err != nil {
		resp.Diagnostics.AddError("Error creating DHCP static lease", err.Error())
		return
	}

	data.ID = types.Int64Value(int64(id))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DHCPStaticLeaseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DHCPStaticLeaseResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	lease, err := r.client.GetDHCPStaticLease(uint(data.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading DHCP static lease", err.Error())
		return
	}
	if lease == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	data.DHCPRangeID = types.Int64Value(int64(lease.DHCPRangeID))
	// Leases that reference an IP object come back without a raw address; keep the configured values.
	if lease.IPRaw != "" {
		data.IP = types.StringValue(lease.IPRaw)
	}
	if lease.MACRaw != "" {
		data.MAC = types.StringValue(lease.MACRaw)
	}
	data.DUID = optionalStringValue(lease.DUIDRaw)
	data.Hostname = types.StringValue(lease.Hostname)
	data.Comments = types.StringValue(lease.Comments)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// optionalStringValue maps an empty API string to null, matching an omitted optional attribute.
func optionalStringValue(v string) types.String {
	if v == "" {
		return types.StringNull()
	}
	return types.StringValue(v)
}

func (r *DHCPStaticLeaseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DHCPStaticLeaseResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateDHCPStaticLease(uint(state.ID.ValueInt64()), dhcpStaticLeaseRequest(&plan)); err != nil {
		resp.Diagnostics.AddError("Error updating DHCP static lease", err.Error())
		return
	}

	plan.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DHCPStaticLeaseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DHCPStaticLeaseResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteDHCPStaticLease(uint(data.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting DHCP static lease", err.Error())
	}
}

func (r *DHCPStaticLeaseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid DHCP static lease ID", fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
