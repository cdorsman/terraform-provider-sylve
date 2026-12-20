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
	_ resource.Resource                = &DHCPRangeResource{}
	_ resource.ResourceWithConfigure   = &DHCPRangeResource{}
	_ resource.ResourceWithImportState = &DHCPRangeResource{}
)

func NewDHCPRangeResource() resource.Resource {
	return &DHCPRangeResource{}
}

// DHCPRangeResource manages an address pool served by the host's DHCP server.
type DHCPRangeResource struct {
	client *client.Client
}

type DHCPRangeResourceModel struct {
	ID               types.Int64  `tfsdk:"id"`
	Type             types.String `tfsdk:"type"`
	StartIP          types.String `tfsdk:"start_ip"`
	EndIP            types.String `tfsdk:"end_ip"`
	StandardSwitchID types.Int64  `tfsdk:"standard_switch_id"`
	ManualSwitchID   types.Int64  `tfsdk:"manual_switch_id"`
	Expiry           types.Int64  `tfsdk:"expiry"`
}

func (r *DHCPRangeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_range"
}

func (r *DHCPRangeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an address pool that the Sylve DHCP server hands out on a switch. " +
			"The switch must be listed in `sylve_dhcp_config` first.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric ID of the DHCP range.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The address family: `ipv4` or `ipv6`. Defaults to `ipv4`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("ipv4"),
			},
			"start_ip": schema.StringAttribute{
				MarkdownDescription: "The first address of the pool.",
				Required:            true,
			},
			"end_ip": schema.StringAttribute{
				MarkdownDescription: "The last address of the pool.",
				Required:            true,
			},
			"standard_switch_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the standard switch that serves the pool. Set either this or `manual_switch_id`.",
				Optional:            true,
			},
			"manual_switch_id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the manual switch that serves the pool. Set either this or `standard_switch_id`.",
				Optional:            true,
			},
			"expiry": schema.Int64Attribute{
				MarkdownDescription: "The lease time in seconds. `0` means infinite; otherwise at least 120.",
				Required:            true,
			},
		},
	}
}

func (r *DHCPRangeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func optionalUint(v types.Int64) *uint {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	id := uint(v.ValueInt64())
	return &id
}

func dhcpRangeRequest(data *DHCPRangeResourceModel) *client.DHCPRangeRequest {
	return &client.DHCPRangeRequest{
		Type:           data.Type.ValueString(),
		StartIP:        data.StartIP.ValueString(),
		EndIP:          data.EndIP.ValueString(),
		StandardSwitch: optionalUint(data.StandardSwitchID),
		ManualSwitch:   optionalUint(data.ManualSwitchID),
		Expiry:         uint(data.Expiry.ValueInt64()),
	}
}

func (r *DHCPRangeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DHCPRangeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	id, err := r.client.CreateDHCPRange(dhcpRangeRequest(&data))
	if err != nil {
		resp.Diagnostics.AddError("Error creating DHCP range", err.Error())
		return
	}

	data.ID = types.Int64Value(int64(id))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DHCPRangeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DHCPRangeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dhcpRange, err := r.client.GetDHCPRange(uint(data.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading DHCP range", err.Error())
		return
	}
	if dhcpRange == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	data.Type = types.StringValue(dhcpRange.Type)
	data.StartIP = types.StringValue(dhcpRange.StartIP)
	data.EndIP = types.StringValue(dhcpRange.EndIP)
	data.StandardSwitchID = optionalInt64(dhcpRange.StandardSwitchID)
	data.ManualSwitchID = optionalInt64(dhcpRange.ManualSwitchID)
	data.Expiry = types.Int64Value(int64(dhcpRange.Expiry))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func optionalInt64(v *uint) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(int64(*v))
}

func (r *DHCPRangeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state DHCPRangeResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.UpdateDHCPRange(uint(state.ID.ValueInt64()), dhcpRangeRequest(&plan)); err != nil {
		resp.Diagnostics.AddError("Error updating DHCP range", err.Error())
		return
	}

	plan.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *DHCPRangeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data DHCPRangeResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteDHCPRange(uint(data.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting DHCP range", err.Error())
	}
}

func (r *DHCPRangeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid DHCP range ID", fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
