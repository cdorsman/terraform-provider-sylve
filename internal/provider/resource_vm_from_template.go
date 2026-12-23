package provider

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/listplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &VMFromTemplateResource{}
	_ resource.ResourceWithConfigure = &VMFromTemplateResource{}
)

func NewVMFromTemplateResource() resource.Resource {
	return &VMFromTemplateResource{}
}

type VMFromTemplateResource struct {
	client *client.Client
}

type VMFromTemplateResourceModel struct {
	RID                      types.Int64  `tfsdk:"rid"`
	TemplateID               types.Int64  `tfsdk:"template_id"`
	Name                     types.String `tfsdk:"name"`
	RewriteCloudInitIdentity types.Bool   `tfsdk:"rewrite_cloud_init_identity"`
	CloudInitPrefix          types.String `tfsdk:"cloud_init_prefix"`
	CloudInitNetworkConfig   types.String `tfsdk:"cloud_init_network_config"`
	InterfaceName            types.String `tfsdk:"interface_name"`
	SwitchName               types.String `tfsdk:"switch_name"`
	SSHPublicKeys            types.List   `tfsdk:"ssh_public_keys"`
}

func (r *VMFromTemplateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_from_template"
}

func (r *VMFromTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Creates a VM by cloning a Sylve VM template. Creation waits for Sylve's asynchronous clone task to finish. Deleting this resource deletes the VM.",
		Attributes: map[string]schema.Attribute{
			"rid": schema.Int64Attribute{
				MarkdownDescription: "RID for the new VM. Must be free in Sylve. Changing it recreates the VM.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"template_id": schema.Int64Attribute{
				MarkdownDescription: "ID of the `sylve_vm_template` to clone. Changing it recreates the VM.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the new VM. When omitted, Sylve chooses one from the template's source VM name and the RID.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()},
			},
			"rewrite_cloud_init_identity": schema.BoolAttribute{
				MarkdownDescription: "When true, Sylve rewrites the clone's cloud-init hostname and instance-id from `cloud_init_prefix` (or the VM name) and the RID. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"cloud_init_prefix": schema.StringAttribute{
				MarkdownDescription: "Prefix for the rewritten cloud-init hostname, used with `rewrite_cloud_init_identity`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"switch_name": schema.StringAttribute{
				MarkdownDescription: "Standard switch for the clone's first interface. When omitted, the non-private switch with the lowest ID is used, so the clone is reachable on the LAN. Set a host-only (private) switch to isolate it. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"cloud_init_network_config": schema.StringAttribute{
				MarkdownDescription: "Raw cloud-init network config (netplan version 2 YAML) for this VM only. It must set `dhcp4: true` for `interface_name`. When omitted, the provider writes a DHCP config for `interface_name`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"interface_name": schema.StringAttribute{
				MarkdownDescription: "Guest interface that gets DHCP on the first interface's switch, for example `enp0s3`. Defaults to `enp0s3`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"ssh_public_keys": schema.ListAttribute{
				MarkdownDescription: "SSH public keys added to the clone's cloud-init `ssh_authorized_keys`, for the guest's default user. Keys already in the template's user data are kept. Requires cloud-init in the guest and a first boot of the clone. Changing it recreates the VM.",
				ElementType:         types.StringType,
				Optional:            true,
				PlanModifiers:       []planmodifier.List{listplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *VMFromTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, "Resource", &resp.Diagnostics)
}

func (r *VMFromTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMFromTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.RID.ValueInt64() < 1 {
		resp.Diagnostics.AddAttributeError(path.Root("rid"), "Invalid VM RID", "The VM RID must be a positive integer.")
		return
	}
	if data.TemplateID.ValueInt64() < 1 {
		resp.Diagnostics.AddAttributeError(path.Root("template_id"), "Invalid template ID", "The template ID must be a positive integer.")
		return
	}

	iface := "enp0s3"
	if isKnownString(data.InterfaceName) {
		iface = data.InterfaceName.ValueString()
	}
	networkConfig := NetplanDHCPConfig(iface)
	if isKnownString(data.CloudInitNetworkConfig) {
		if err := ValidateDHCPNetworkConfig(data.CloudInitNetworkConfig.ValueString(), iface); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("cloud_init_network_config"), "Invalid network config", err.Error())
			return
		}
		networkConfig = data.CloudInitNetworkConfig.ValueString()
	}

	switches, err := r.client.ListStandardSwitches()
	if err != nil {
		resp.Diagnostics.AddError("Error listing switches", err.Error())
		return
	}
	firstSwitch, err := PickFirstSwitch(switches, data.SwitchName.ValueString())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("switch_name"), "Invalid switch", err.Error())
		return
	}

	var sshKeys []string
	if !data.SSHPublicKeys.IsNull() && !data.SSHPublicKeys.IsUnknown() {
		resp.Diagnostics.Append(data.SSHPublicKeys.ElementsAs(ctx, &sshKeys, false)...)
		if resp.Diagnostics.HasError() {
			return
		}
		if err := ValidateSSHPublicKeys(sshKeys); err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("ssh_public_keys"), "Invalid SSH public key", err.Error())
			return
		}
	}

	rid := uint(data.RID.ValueInt64())
	createReq := &client.VMFromTemplateRequest{
		Mode:                     "single",
		RID:                      rid,
		RewriteCloudInitIdentity: data.RewriteCloudInitIdentity.ValueBool(),
		CloudInitPrefix:          data.CloudInitPrefix.ValueString(),
	}
	if !data.Name.IsNull() && !data.Name.IsUnknown() {
		createReq.Name = data.Name.ValueString()
	}

	task, err := r.client.CreateVMFromTemplate(uint(data.TemplateID.ValueInt64()), createReq)
	if err != nil {
		resp.Diagnostics.AddError("Error starting VM clone from template", err.Error())
		return
	}
	if task == nil || task.TaskID == 0 {
		resp.Diagnostics.AddError("Invalid VM clone response", "Sylve did not return a valid lifecycle task ID.")
		return
	}

	if err := r.waitForClone(ctx, task.TaskID); err != nil {
		resp.Diagnostics.AddError("Error waiting for VM clone", err.Error())
		return
	}

	cloned, err := r.client.GetVM(rid)
	if err != nil {
		resp.Diagnostics.AddError("Error reading cloned VM", err.Error())
		return
	}
	first := FirstVMNetwork(cloned.Networks)
	if first == nil {
		resp.Diagnostics.AddError("Cloned VM has no network interface", "The clone has no interface to attach to the first switch.")
		return
	}
	if first.EffectiveSwitchName() != firstSwitch {
		if _, err := r.client.UpdateVMNetwork(rid, first.ID, &client.VMNetworkUpdateRequest{SwitchName: firstSwitch}); err != nil {
			resp.Diagnostics.AddError("Error attaching first interface to switch", err.Error())
			return
		}
	}

	if err := r.client.SetVMSerialConsole(rid, true); err != nil {
		resp.Diagnostics.AddError("Error enabling serial console on cloned VM", err.Error())
		return
	}

	userData := types.StringNull()
	if len(sshKeys) > 0 {
		merged, err := AddSSHKeysToUserData(cloned.CloudInitData, sshKeys)
		if err != nil {
			resp.Diagnostics.AddAttributeError(path.Root("ssh_public_keys"), "Error adding SSH keys to cloud-init", err.Error())
			return
		}
		userData = types.StringValue(merged)
	}

	if err := updateVMCloudInit(r.client, rid, userData, types.StringNull(), types.StringValue(networkConfig)); err != nil {
		resp.Diagnostics.AddError("Error writing cloud-init settings to cloned VM", err.Error())
		return
	}

	vm, err := r.client.GetVM(rid)
	if err != nil {
		resp.Diagnostics.AddError("Error reading cloned VM", err.Error())
		return
	}

	data.Name = types.StringValue(vm.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMFromTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMFromTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vm, err := r.client.GetVM(uint(data.RID.ValueInt64()))
	if err != nil {
		if client.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Error reading VM", err.Error())
		return
	}

	data.Name = types.StringValue(vm.Name)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Update is never reached: every configurable attribute forces replacement.
func (r *VMFromTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan VMFromTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMFromTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMFromTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteVM(uint(data.RID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting VM", err.Error())
	}
}

func (r *VMFromTemplateResource) waitForClone(ctx context.Context, taskID uint) error {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeout := time.NewTimer(time.Hour)
	defer timeout.Stop()

	for {
		task, err := r.client.GetLifecycleTask(taskID)
		if err != nil {
			return fmt.Errorf("reading clone task %d: %w", taskID, err)
		}

		switch task.Status {
		case "queued", "running":
		case "failed":
			reason := task.Error
			if reason == "" {
				reason = task.Message
			}
			if reason == "" {
				reason = "Sylve reported that the clone task failed."
			}
			return fmt.Errorf("clone task %d failed: %s", taskID, reason)
		case "success":
			return nil
		default:
			return fmt.Errorf("clone task %d returned unexpected status %q", taskID, task.Status)
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-timeout.C:
			return fmt.Errorf("timed out after one hour waiting for clone task %d", taskID)
		case <-ticker.C:
		}
	}
}
