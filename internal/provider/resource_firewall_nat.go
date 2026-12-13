package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &FirewallNATResource{}
	_ resource.ResourceWithConfigure   = &FirewallNATResource{}
	_ resource.ResourceWithImportState = &FirewallNATResource{}
)

func NewFirewallNATResource() resource.Resource {
	return &FirewallNATResource{}
}

type FirewallNATResource struct {
	client *client.Client
}

type FirewallNATResourceModel struct {
	ID                types.Int64  `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Description       types.String `tfsdk:"description"`
	Enabled           types.Bool   `tfsdk:"enabled"`
	Log               types.Bool   `tfsdk:"log"`
	Priority          types.Int64  `tfsdk:"priority"`
	NATType           types.String `tfsdk:"nat_type"`
	Family            types.String `tfsdk:"family"`
	Protocol          types.String `tfsdk:"protocol"`
	IngressInterfaces types.List   `tfsdk:"ingress_interfaces"`
	EgressInterfaces  types.List   `tfsdk:"egress_interfaces"`
	Source            types.String `tfsdk:"source"`
	Destination       types.String `tfsdk:"destination"`
	DestinationPorts  types.String `tfsdk:"destination_ports"`
	TranslateMode     types.String `tfsdk:"translate_mode"`
	TranslateTo       types.String `tfsdk:"translate_to"`
	DNATTarget        types.String `tfsdk:"dnat_target"`
	RedirectPorts     types.String `tfsdk:"redirect_ports"`
}

func (r *FirewallNATResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_firewall_nat"
}

func rawStringAttribute(description string) schema.StringAttribute {
	return schema.StringAttribute{
		MarkdownDescription: description,
		Optional:            true,
		Computed:            true,
		Default:             stringdefault.StaticString(""),
	}
}

func (r *FirewallNATResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	emptyList := listdefault.StaticValue(types.ListValueMust(types.StringType, []attr.Value{}))

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve firewall NAT rule (source NAT, destination NAT or 1:1 NAT). Rules only take effect while the `firewall` service is enabled.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric ID of the NAT rule.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the rule (at most 128 characters).",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the rule.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether the rule is active. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
			},
			"log": schema.BoolAttribute{
				MarkdownDescription: "Whether matching traffic is logged. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"priority": schema.Int64Attribute{
				MarkdownDescription: "Rule priority (at most 1000000). Assigned by Sylve when omitted.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"nat_type": schema.StringAttribute{
				MarkdownDescription: "The NAT type: `snat`, `dnat` or `binat`.",
				Required:            true,
			},
			"family": schema.StringAttribute{
				MarkdownDescription: "The address family: `any`, `inet` or `inet6`.",
				Required:            true,
			},
			"protocol": schema.StringAttribute{
				MarkdownDescription: "The protocol: `any`, `tcp`, `udp`, `tcp_udp`, `icmp` or `icmp6`.",
				Required:            true,
			},
			"ingress_interfaces": schema.ListAttribute{
				MarkdownDescription: "Interfaces the traffic arrives on.",
				ElementType:         types.StringType,
				Required:            true,
			},
			"egress_interfaces": schema.ListAttribute{
				MarkdownDescription: "Interfaces the traffic leaves on. Required by Sylve for `snat` and `binat` rules.",
				ElementType:         types.StringType,
				Optional:            true,
				Computed:            true,
				Default:             emptyList,
			},
			"source":            rawStringAttribute("Source address or network (raw value)."),
			"destination":       rawStringAttribute("Destination address or network (raw value)."),
			"destination_ports": rawStringAttribute("Destination port or port range (raw value)."),
			"translate_mode": schema.StringAttribute{
				MarkdownDescription: "For `snat` rules only: `interface` or `address`. Leave unset for `dnat` and `binat`.",
				Optional:            true,
			},
			"translate_to":   rawStringAttribute("Address to translate to when `translate_mode` is `address` (raw value)."),
			"dnat_target":    rawStringAttribute("Address to redirect traffic to for `dnat` rules (raw value)."),
			"redirect_ports": rawStringAttribute("Port or port range to redirect traffic to for `dnat` rules (raw value)."),
		},
	}
}

func (r *FirewallNATResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *FirewallNATResource) rule(ctx context.Context, data *FirewallNATResourceModel) (*client.FirewallNATRule, error) {
	var ingress, egress []string
	if diags := data.IngressInterfaces.ElementsAs(ctx, &ingress, false); diags.HasError() {
		return nil, fmt.Errorf("ingress_interfaces must be a list of strings")
	}
	if diags := data.EgressInterfaces.ElementsAs(ctx, &egress, false); diags.HasError() {
		return nil, fmt.Errorf("egress_interfaces must be a list of strings")
	}
	if egress == nil {
		egress = []string{}
	}

	return &client.FirewallNATRule{
		Name:              data.Name.ValueString(),
		Description:       data.Description.ValueString(),
		Enabled:           data.Enabled.ValueBool(),
		Log:               data.Log.ValueBool(),
		Priority:          data.Priority.ValueInt64(),
		NATType:           data.NATType.ValueString(),
		Family:            data.Family.ValueString(),
		Protocol:          data.Protocol.ValueString(),
		IngressInterfaces: ingress,
		EgressInterfaces:  egress,
		SourceRaw:         data.Source.ValueString(),
		DestRaw:           data.Destination.ValueString(),
		DstPortsRaw:       data.DestinationPorts.ValueString(),
		TranslateMode:     data.TranslateMode.ValueString(),
		TranslateToRaw:    data.TranslateTo.ValueString(),
		DNATTargetRaw:     data.DNATTarget.ValueString(),
		RedirectPortsRaw:  data.RedirectPorts.ValueString(),
	}, nil
}

func (r *FirewallNATResource) fill(ctx context.Context, data *FirewallNATResourceModel, rule *client.FirewallNATRule) error {
	ingress, diags := types.ListValueFrom(ctx, types.StringType, rule.IngressInterfaces)
	if diags.HasError() {
		return fmt.Errorf("invalid ingress interfaces")
	}
	egressValues := rule.EgressInterfaces
	if egressValues == nil {
		egressValues = []string{}
	}
	egress, diags := types.ListValueFrom(ctx, types.StringType, egressValues)
	if diags.HasError() {
		return fmt.Errorf("invalid egress interfaces")
	}

	data.ID = types.Int64Value(rule.ID)
	data.Name = types.StringValue(rule.Name)
	data.Description = types.StringValue(rule.Description)
	data.Enabled = types.BoolValue(rule.Enabled)
	data.Log = types.BoolValue(rule.Log)
	data.Priority = types.Int64Value(rule.Priority)
	data.NATType = types.StringValue(rule.NATType)
	data.Family = types.StringValue(rule.Family)
	data.Protocol = types.StringValue(rule.Protocol)
	data.IngressInterfaces = ingress
	data.EgressInterfaces = egress
	data.Source = types.StringValue(rule.SourceRaw)
	data.Destination = types.StringValue(rule.DestRaw)
	data.DestinationPorts = types.StringValue(rule.DstPortsRaw)
	// Sylve reports a default translate mode for every rule but rejects it for dnat, so only track it when configured.
	if !data.TranslateMode.IsNull() {
		data.TranslateMode = types.StringValue(rule.TranslateMode)
	}
	data.TranslateTo = types.StringValue(rule.TranslateToRaw)
	data.DNATTarget = types.StringValue(rule.DNATTargetRaw)
	data.RedirectPorts = types.StringValue(rule.RedirectPortsRaw)

	return nil
}

func (r *FirewallNATResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan FirewallNATResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.rule(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule", err.Error())
		return
	}

	id, err := r.client.CreateFirewallNATRule(rule)
	if err != nil {
		resp.Diagnostics.AddError("Error creating NAT rule", err.Error())
		return
	}

	// The create endpoint always enables the rule, so a disabled rule needs a follow-up update.
	if !rule.Enabled {
		if err := r.client.UpdateFirewallNATRule(id, rule); err != nil {
			resp.Diagnostics.AddError("Error disabling NAT rule", err.Error())
			return
		}
	}

	created, err := r.client.GetFirewallNATRule(id)
	if err != nil || created == nil {
		resp.Diagnostics.AddError("Error reading NAT rule after creation", fmt.Sprintf("%v", err))
		return
	}

	if err := r.fill(ctx, &plan, created); err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule response", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *FirewallNATResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.client.GetFirewallNATRule(data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading NAT rule", err.Error())
		return
	}
	if rule == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	if err := r.fill(ctx, &data, rule); err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule response", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *FirewallNATResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state FirewallNATResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	rule, err := r.rule(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule", err.Error())
		return
	}

	id := state.ID.ValueInt64()
	if err := r.client.UpdateFirewallNATRule(id, rule); err != nil {
		resp.Diagnostics.AddError("Error updating NAT rule", err.Error())
		return
	}

	updated, err := r.client.GetFirewallNATRule(id)
	if err != nil || updated == nil {
		resp.Diagnostics.AddError("Error reading NAT rule after update", fmt.Sprintf("%v", err))
		return
	}

	if err := r.fill(ctx, &plan, updated); err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule response", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *FirewallNATResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data FirewallNATResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteFirewallNATRule(data.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting NAT rule", err.Error())
	}
}

func (r *FirewallNATResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid NAT rule ID", fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
