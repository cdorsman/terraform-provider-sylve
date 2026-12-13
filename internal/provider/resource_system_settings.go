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
	_ resource.Resource              = &SystemSettingsResource{}
	_ resource.ResourceWithConfigure = &SystemSettingsResource{}
)

func NewSystemSettingsResource() resource.Resource {
	return &SystemSettingsResource{}
}

type SystemSettingsResource struct {
	client *client.Client
}

type SystemSettingsResourceModel struct {
	Hostname   types.String `tfsdk:"hostname"`
	Timezone   types.String `tfsdk:"timezone"`
	DNSServers types.List   `tfsdk:"dns_servers"`
}

func (r *SystemSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_settings"
}

func (r *SystemSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages basic system settings on Sylve.",
		Attributes: map[string]schema.Attribute{
			"hostname": schema.StringAttribute{
				MarkdownDescription: "The hostname of the system.",
				Optional:            true,
			},
			"timezone": schema.StringAttribute{
				MarkdownDescription: "The timezone for the system (e.g., UTC, America/New_York).",
				Optional:            true,
			},
			"dns_servers": schema.ListAttribute{
				ElementType:         types.StringType,
				MarkdownDescription: "List of DNS server IP addresses.",
				Optional:            true,
			},
		},
	}
}

func (r *SystemSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SystemSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SystemSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	settings := &client.SystemSettings{
		Hostname: data.Hostname.ValueString(),
		Timezone: data.Timezone.ValueString(),
	}

	var dnsServers []string
	if !data.DNSServers.IsNull() {
		resp.Diagnostics.Append(data.DNSServers.ElementsAs(ctx, &dnsServers, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		settings.DNSServers = dnsServers
	}

	result, err := r.client.UpdateSystemSettings(settings)
	if err != nil {
		resp.Diagnostics.AddError("Error updating system settings", err.Error())
		return
	}

	data.Hostname = types.StringValue(result.Hostname)
	data.Timezone = types.StringValue(result.Timezone)

	dnsServersList, diags := types.ListValueFrom(ctx, types.StringType, result.DNSServers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.DNSServers = dnsServersList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SystemSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data SystemSettingsResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.GetSystemSettings()
	if err != nil {
		resp.Diagnostics.AddError("Error reading system settings", err.Error())
		return
	}

	data.Hostname = types.StringValue(settings.Hostname)
	data.Timezone = types.StringValue(settings.Timezone)

	dnsServersList, diags := types.ListValueFrom(ctx, types.StringType, settings.DNSServers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.DNSServers = dnsServersList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SystemSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data SystemSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	settings := &client.SystemSettings{
		Hostname: data.Hostname.ValueString(),
		Timezone: data.Timezone.ValueString(),
	}

	var dnsServers []string
	if !data.DNSServers.IsNull() {
		resp.Diagnostics.Append(data.DNSServers.ElementsAs(ctx, &dnsServers, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		settings.DNSServers = dnsServers
	}

	result, err := r.client.UpdateSystemSettings(settings)
	if err != nil {
		resp.Diagnostics.AddError("Error updating system settings", err.Error())
		return
	}

	data.Hostname = types.StringValue(result.Hostname)
	data.Timezone = types.StringValue(result.Timezone)

	dnsServersList, diags := types.ListValueFrom(ctx, types.StringType, result.DNSServers)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.DNSServers = dnsServersList

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SystemSettingsResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// System settings resource can't be deleted, just remove from state
	// In a real scenario, you might want to reset to defaults
}
