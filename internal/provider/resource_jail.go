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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &JailResource{}
	_ resource.ResourceWithConfigure = &JailResource{}
)

func NewJailResource() resource.Resource {
	return &JailResource{}
}

type JailResource struct {
	client *client.Client
}

type JailResourceModel struct {
	Ctid          types.Int64  `tfsdk:"ctid"`
	Name          types.String `tfsdk:"name"`
	Description   types.String `tfsdk:"description"`
	Hostname      types.String `tfsdk:"hostname"`
	Pool          types.String `tfsdk:"pool"`
	Type          types.String `tfsdk:"type"`
	BootstrapName types.String `tfsdk:"bootstrap_name"`
	SwitchName    types.String `tfsdk:"switch_name"`
	DHCP          types.Bool   `tfsdk:"dhcp"`
	Cores         types.Int64  `tfsdk:"cores"`
	Memory        types.Int64  `tfsdk:"memory"`
	StartAtBoot   types.Bool   `tfsdk:"start_at_boot"`
	StartOnCreate types.Bool   `tfsdk:"start_on_create"`
}

func (r *JailResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jail"
}

func (r *JailResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceStr := []planmodifier.String{stringplanmodifier.RequiresReplace()}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve jail. Changing `cores` or `memory` updates the running jail; `cores` and `memory` enable resource limits when set.",
		Attributes: map[string]schema.Attribute{
			"ctid": schema.Int64Attribute{
				MarkdownDescription: "The container ID (CTID) to assign. Must be unique on the Sylve node. Changing it recreates the jail.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the jail.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the jail.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "The hostname of the jail. Changing it recreates the jail.",
				Optional:            true,
				Computed:            true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.RequiresReplace(),
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"pool": schema.StringAttribute{
				MarkdownDescription: "ZFS pool (registered in Sylve) that holds the jail. Changing it recreates the jail.",
				Required:            true,
				PlanModifiers:       replaceStr,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Jail type: `freebsd` or `linux`. Changing it recreates the jail.",
				Required:            true,
				PlanModifiers:       replaceStr,
			},
			"bootstrap_name": schema.StringAttribute{
				MarkdownDescription: "Name of an existing bootstrap to use as the jail's base, for example `15-0-Minimal`. Changing it recreates the jail.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"switch_name": schema.StringAttribute{
				MarkdownDescription: "Name of the standard switch to attach the jail to. Changing it recreates the jail.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"dhcp": schema.BoolAttribute{
				MarkdownDescription: "Whether the jail's network uses DHCP. Defaults to `false`. Changing it recreates the jail.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"cores": schema.Int64Attribute{
				MarkdownDescription: "CPU core limit. Setting `cores` or `memory` enables resource limits.",
				Optional:            true,
			},
			"memory": schema.Int64Attribute{
				MarkdownDescription: "Memory limit in bytes. Setting `cores` or `memory` enables resource limits.",
				Optional:            true,
			},
			"start_at_boot": schema.BoolAttribute{
				MarkdownDescription: "Whether the jail starts when the host boots. Defaults to `false`. Changing it recreates the jail.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"start_on_create": schema.BoolAttribute{
				MarkdownDescription: "Whether to start the jail after it is created. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

func (r *JailResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, "Resource", &resp.Diagnostics)
}

func (r *JailResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	createReq := &client.JailCreateRequest{
		CTID:           uint(data.Ctid.ValueInt64()),
		Name:           data.Name.ValueString(),
		Pool:           data.Pool.ValueString(),
		Type:           data.Type.ValueString(),
		BootstrapName:  data.BootstrapName.ValueString(),
		SwitchName:     data.SwitchName.ValueString(),
		DHCP:           data.DHCP.ValueBool(),
		Description:    data.Description.ValueString(),
		Hostname:       data.Hostname.ValueString(),
		ResourceLimits: !data.Cores.IsNull() || !data.Memory.IsNull(),
		Cores:          data.Cores.ValueInt64(),
		Memory:         data.Memory.ValueInt64(),
		StartAtBoot:    data.StartAtBoot.ValueBool(),
	}

	if err := r.client.CreateJail(createReq); err != nil {
		resp.Diagnostics.AddError("Error creating jail", err.Error())
		return
	}

	jail, err := r.client.GetJail(createReq.CTID)
	if err != nil {
		resp.Diagnostics.AddError("Error reading jail after creation", err.Error())
		return
	}

	data.Hostname = types.StringValue(jail.Hostname)

	if data.StartOnCreate.ValueBool() {
		if err := r.client.StartJail(createReq.CTID); err != nil {
			resp.Diagnostics.AddError("Error starting jail after creation", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JailResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	jail, err := r.client.GetJail(uint(data.Ctid.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading jail", err.Error())
		return
	}

	data.Name = types.StringValue(jail.Name)
	data.Description = types.StringValue(jail.Description)
	data.Hostname = types.StringValue(jail.Hostname)
	data.Type = types.StringValue(jail.Type)
	data.StartAtBoot = types.BoolValue(jail.StartAtBoot)

	// Limits are only tracked when the configuration sets them, otherwise 0 would cause drift.
	if !data.Cores.IsNull() {
		data.Cores = types.Int64Value(jail.Cores)
	}
	if !data.Memory.IsNull() {
		data.Memory = types.Int64Value(jail.Memory)
	}

	// Placement is only filled when it is missing from state, which is the import case.
	// Refreshing it on every read could hide a switch or pool that was changed outside Terraform.
	if data.Pool.IsNull() {
		for _, storage := range jail.Storages {
			if storage.Pool != "" {
				data.Pool = types.StringValue(storage.Pool)
				break
			}
		}
	}
	if len(jail.Networks) > 0 {
		network := jail.Networks[0]
		if data.DHCP.IsNull() {
			data.DHCP = types.BoolValue(network.DHCP)
		}
		if data.SwitchName.IsNull() && network.StandardSwitch != nil {
			data.SwitchName = types.StringValue(network.StandardSwitch.Name)
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JailResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state JailResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	ctid := uint(plan.Ctid.ValueInt64())

	if !plan.Name.Equal(state.Name) {
		if err := r.client.UpdateJailName(ctid, plan.Name.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating jail name", err.Error())
			return
		}
	}

	if !plan.Description.Equal(state.Description) {
		if err := r.client.UpdateJailDescription(ctid, plan.Description.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating jail description", err.Error())
			return
		}
	}

	if !plan.Cores.IsNull() && !plan.Cores.Equal(state.Cores) {
		if err := r.client.UpdateJailCores(ctid, plan.Cores.ValueInt64()); err != nil {
			resp.Diagnostics.AddError("Error updating jail cores", err.Error())
			return
		}
	}

	if !plan.Memory.IsNull() && !plan.Memory.Equal(state.Memory) {
		if err := r.client.UpdateJailMemory(ctid, plan.Memory.ValueInt64()); err != nil {
			resp.Diagnostics.AddError("Error updating jail memory", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *JailResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteJail(uint(data.Ctid.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting jail", err.Error())
		return
	}
}

func (r *JailResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	ctid, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid jail CTID", fmt.Sprintf("Expected a numeric CTID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("ctid"), ctid)...)
}
