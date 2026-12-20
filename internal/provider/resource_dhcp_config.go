package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &DHCPConfigResource{}
	_ resource.ResourceWithConfigure = &DHCPConfigResource{}
)

func NewDHCPConfigResource() resource.Resource {
	return &DHCPConfigResource{}
}

// DHCPConfigResource manages the host's single DHCP server configuration.
type DHCPConfigResource struct {
	client *client.Client
}

type DHCPConfigResourceModel struct {
	ID                types.Int64  `tfsdk:"id"`
	StandardSwitchIDs types.Set    `tfsdk:"standard_switch_ids"`
	ManualSwitchIDs   types.Set    `tfsdk:"manual_switch_ids"`
	DNSServers        types.List   `tfsdk:"dns_servers"`
	Domain            types.String `tfsdk:"domain"`
	ExpandHosts       types.Bool   `tfsdk:"expand_hosts"`
}

func (r *DHCPConfigResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_config"
}

func (r *DHCPConfigResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the Sylve DHCP server configuration. Sylve has one DHCP configuration per host, so this resource is a singleton: " +
			"the switch lists are replaced as a whole. Destroying the resource only removes it from Terraform state and leaves the host configuration unchanged. " +
			"Address pools are managed with `sylve_dhcp_range`, and a switch must be listed here before a range can be created on it.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The ID of the DHCP configuration.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"standard_switch_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the standard switches that the DHCP server serves. Replaces the full set on every change.",
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"manual_switch_ids": schema.SetAttribute{
				MarkdownDescription: "IDs of the manual switches that the DHCP server serves. Replaces the full set on every change.",
				ElementType:         types.Int64Type,
				Optional:            true,
			},
			"dns_servers": schema.ListAttribute{
				MarkdownDescription: "DNS servers that are handed out to DHCP clients.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "The DNS domain that is handed out to DHCP clients. Defaults to `lan`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("lan"),
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"expand_hosts": schema.BoolAttribute{
				MarkdownDescription: "Whether hostnames in the local hosts file get the domain appended. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
		},
	}
}

func (r *DHCPConfigResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

// dhcpConfigRequest builds the full replacement request. Unknown values (not
// configured and not yet computed) keep the host's current settings.
func (r *DHCPConfigResource) dhcpConfigRequest(ctx context.Context, data *DHCPConfigResourceModel) (*client.DHCPConfigRequest, diag.Diagnostics) {
	var diags diag.Diagnostics

	current, err := r.client.GetDHCPConfig()
	if err != nil {
		diags.AddError("Error reading DHCP config", err.Error())
		return nil, diags
	}

	body := &client.DHCPConfigRequest{
		StandardSwitches: []uint{},
		ManualSwitches:   []uint{},
		DNSServers:       current.DNSServers,
		Domain:           current.Domain,
		ExpandHosts:      current.ExpandHosts,
	}

	standard, d := setToUints(ctx, data.StandardSwitchIDs)
	diags.Append(d...)
	body.StandardSwitches = standard

	manual, d := setToUints(ctx, data.ManualSwitchIDs)
	diags.Append(d...)
	body.ManualSwitches = manual

	if !data.DNSServers.IsUnknown() {
		var servers []string
		diags.Append(data.DNSServers.ElementsAs(ctx, &servers, false)...)
		body.DNSServers = servers
	}
	if !data.Domain.IsUnknown() {
		body.Domain = data.Domain.ValueString()
	}
	if !data.ExpandHosts.IsUnknown() {
		body.ExpandHosts = data.ExpandHosts.ValueBool()
	}

	return body, diags
}

// setToUints turns a set of switch IDs into a slice. A null set yields an empty slice.
func setToUints(ctx context.Context, set types.Set) ([]uint, diag.Diagnostics) {
	var ids []int64
	diags := set.ElementsAs(ctx, &ids, false)

	out := make([]uint, 0, len(ids))
	for _, id := range ids {
		out = append(out, uint(id))
	}
	return out, diags
}

// uintsToSet returns null for an empty list, matching an omitted optional attribute in configuration.
func uintsToSet(ids []client.DHCPSwitchRef) (types.Set, diag.Diagnostics) {
	if len(ids) == 0 {
		return types.SetNull(types.Int64Type), nil
	}
	values := make([]attr.Value, 0, len(ids))
	for _, ref := range ids {
		values = append(values, types.Int64Value(int64(ref.ID)))
	}
	return types.SetValue(types.Int64Type, values)
}

// fillFromConfig copies the host's configuration into the model.
func (r *DHCPConfigResource) fillFromConfig(ctx context.Context, data *DHCPConfigResourceModel, config *client.DHCPConfig) diag.Diagnostics {
	var diags diag.Diagnostics

	data.ID = types.Int64Value(int64(config.ID))
	data.StandardSwitchIDs, diags = uintsToSet(config.StandardSwitches)
	if diags.HasError() {
		return diags
	}
	data.ManualSwitchIDs, diags = uintsToSet(config.ManualSwitches)
	if diags.HasError() {
		return diags
	}
	data.DNSServers, diags = types.ListValueFrom(ctx, types.StringType, config.DNSServers)
	if diags.HasError() {
		return diags
	}
	data.Domain = types.StringValue(config.Domain)
	data.ExpandHosts = types.BoolValue(config.ExpandHosts)

	return diags
}

func (r *DHCPConfigResource) apply(ctx context.Context, data *DHCPConfigResourceModel) diag.Diagnostics {
	body, diags := r.dhcpConfigRequest(ctx, data)
	if diags.HasError() {
		return diags
	}

	if err := r.client.ModifyDHCPConfig(body); err != nil {
		diags.AddError("Error updating DHCP config", err.Error())
		return diags
	}

	config, err := r.client.GetDHCPConfig()
	if err != nil {
		diags.AddError("Error reading DHCP config", err.Error())
		return diags
	}

	return r.fillFromConfig(ctx, data, config)
}

func (r *DHCPConfigResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data DHCPConfigResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.apply(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DHCPConfigResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data DHCPConfigResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	config, err := r.client.GetDHCPConfig()
	if err != nil {
		resp.Diagnostics.AddError("Error reading DHCP config", err.Error())
		return
	}

	resp.Diagnostics.Append(r.fillFromConfig(ctx, &data, config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *DHCPConfigResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan DHCPConfigResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(r.apply(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

// Delete only forgets the resource. Clearing the switch lists would turn DHCP
// off for every switch on the host, so the host configuration is left as is.
func (r *DHCPConfigResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}
