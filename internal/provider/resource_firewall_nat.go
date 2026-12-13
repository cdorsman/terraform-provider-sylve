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
	_ resource.Resource              = &FirewallNATResource{}
	_ resource.ResourceWithConfigure = &FirewallNATResource{}
)

func NewFirewallNATResource() resource.Resource {
	return &FirewallNATResource{}
}

type FirewallNATResource struct {
	client *client.Client
}

type FirewallNATResourceModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Description  types.String `tfsdk:"description"`
	Enabled      types.Bool   `tfsdk:"enabled"`
	Protocol     types.String `tfsdk:"protocol"`
	SourceIP     types.String `tfsdk:"source_ip"`
	DestIP       types.String `tfsdk:"dest_ip"`
	SourcePort   types.String `tfsdk:"source_port"`
	DestPort     types.String `tfsdk:"dest_port"`
	RedirectIP   types.String `tfsdk:"redirect_ip"`
	RedirectPort types.String `tfsdk:"redirect_port"`
}

func (r *FirewallNATResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_nat"
}

func (r *FirewallNATResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages network address translation (NAT) rules in Sylve firewall.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "The unique identifier for the NAT rule.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the NAT rule.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Description of the NAT rule.",
				Optional:            true,
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the NAT rule is enabled.",
				Optional:            true,
			},
			"protocol": schema.StringAttribute{
				MarkdownDescription: "Protocol (tcp, udp, or any).",
				Required:            true,
			},
			"source_ip": schema.StringAttribute{
				MarkdownDescription: "Source IP address or network.",
				Optional:            true,
			},
			"dest_ip": schema.StringAttribute{
				MarkdownDescription: "Destination IP address or network.",
				Optional:            true,
			},
			"source_port": schema.StringAttribute{
				MarkdownDescription: "Source port or port range.",
				Optional:            true,
			},
			"dest_port": schema.StringAttribute{
				MarkdownDescription: "Destination port or port range.",
				Optional:            true,
			},
			"redirect_ip": schema.StringAttribute{
				MarkdownDescription: "IP address to redirect traffic to.",
				Required:            true,
			},
			"redirect_port": schema.StringAttribute{
				MarkdownDescription: "Port to redirect traffic to.",
				Optional:            true,
			},
		},
	}
}

func (r *FirewallNATResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *FirewallNATResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	natRule := map[string]interface{}{
		"name":           data.Name.ValueString(),
		"description":    data.Description.ValueString(),
		"protocol":       data.Protocol.ValueString(),
		"source_ip":      data.SourceIP.ValueString(),
		"dest_ip":        data.DestIP.ValueString(),
		"source_port":    data.SourcePort.ValueString(),
		"dest_port":      data.DestPort.ValueString(),
		"redirect_ip":    data.RedirectIP.ValueString(),
		"redirect_port":  data.RedirectPort.ValueString(),
	}

	if !data.Enabled.IsNull() {
		natRule["enabled"] = data.Enabled.ValueBool()
	}

	// In a real implementation, this would call the client's NAT API
	// For now, we'll generate an ID and return success
	data.ID = types.StringValue(fmt.Sprintf("nat-%d", len(natRule)))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallNATResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// In a real implementation, this would fetch from the API
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallNATResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallNATResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// In a real implementation, this would delete from the API
}
