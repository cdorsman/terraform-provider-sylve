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
	Pools    types.Set `tfsdk:"pools"`
	Services types.Set `tfsdk:"services"`
}

func (r *SystemSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_system_settings"
}

func (r *SystemSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the node-wide Sylve settings: which ZFS pools Sylve may use and which services are enabled. " +
			"There is one set of settings per node. Destroying this resource only removes it from Terraform state and does not change the node.",
		Attributes: map[string]schema.Attribute{
			"pools": schema.SetAttribute{
				MarkdownDescription: "Complete set of existing ZFS pool names that Sylve may use for guests. Pools missing here are no longer usable for new VMs and jails.",
				ElementType:         types.StringType,
				Required:            true,
			},
			"services": schema.SetAttribute{
				MarkdownDescription: "Complete set of enabled services: `dhcp-server`, `jails`, `samba-server`, `virtualization`, `wol-server`, `firewall`, `wireguard`, `iscsi`, `nfs`, `mdns` or `containers`. " +
					"When set, listed services are enabled and every other service is disabled. When omitted, services are not managed.",
				ElementType: types.StringType,
				Optional:    true,
			},
		},
	}
}

func (r *SystemSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *SystemSettingsResource) apply(ctx context.Context, plan *SystemSettingsResourceModel) error {
	var pools []string
	if diags := plan.Pools.ElementsAs(ctx, &pools, false); diags.HasError() {
		return fmt.Errorf("pools must be a set of strings")
	}

	if err := r.client.SetUsablePools(pools); err != nil {
		return fmt.Errorf("setting usable pools: %w", err)
	}

	if plan.Services.IsNull() {
		return nil
	}

	var desired []string
	if diags := plan.Services.ElementsAs(ctx, &desired, false); diags.HasError() {
		return fmt.Errorf("services must be a set of strings")
	}

	current, err := r.client.GetSystemSettings()
	if err != nil {
		return fmt.Errorf("reading current services: %w", err)
	}

	want := make(map[string]bool, len(desired))
	for _, s := range desired {
		want[s] = true
	}
	have := make(map[string]bool, len(current.Services))
	for _, s := range current.Services {
		have[s] = true
	}

	for s := range want {
		if !have[s] {
			if err := r.client.SetServiceEnabled(s, true); err != nil {
				return fmt.Errorf("enabling service %q: %w", s, err)
			}
		}
	}
	for s := range have {
		if !want[s] {
			if err := r.client.SetServiceEnabled(s, false); err != nil {
				return fmt.Errorf("disabling service %q: %w", s, err)
			}
		}
	}

	return nil
}

func (r *SystemSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data SystemSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.apply(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Error applying system settings", err.Error())
		return
	}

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

	pools, diags := types.SetValueFrom(ctx, types.StringType, settings.Pools)
	resp.Diagnostics.Append(diags...)
	data.Pools = pools

	if !data.Services.IsNull() {
		services, diags := types.SetValueFrom(ctx, types.StringType, settings.Services)
		resp.Diagnostics.Append(diags...)
		data.Services = services
	}

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *SystemSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan SystemSettingsResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.apply(ctx, &plan); err != nil {
		resp.Diagnostics.AddError("Error applying system settings", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete intentionally leaves the node unchanged: resetting pools or services could break running guests.
func (r *SystemSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
