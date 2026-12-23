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
	_ resource.Resource              = &VMResource{}
	_ resource.ResourceWithConfigure = &VMResource{}
)

func NewVMResource() resource.Resource {
	return &VMResource{}
}

type VMResource struct {
	client *client.Client
}

type VMResourceModel struct {
	RID                  types.Int64  `tfsdk:"rid"`
	Name                 types.String `tfsdk:"name"`
	Description          types.String `tfsdk:"description"`
	CPUSockets           types.Int64  `tfsdk:"cpu_sockets"`
	CPUCores             types.Int64  `tfsdk:"cpu_cores"`
	CPUThreads           types.Int64  `tfsdk:"cpu_threads"`
	RAM                  types.Int64  `tfsdk:"ram"`
	TimeOffset           types.String `tfsdk:"time_offset"`
	ISO                  types.String `tfsdk:"iso"`
	StoragePool          types.String `tfsdk:"storage_pool"`
	StorageSize          types.Int64  `tfsdk:"storage_size"`
	StorageType          types.String `tfsdk:"storage_type"`
	StorageEmulationType types.String `tfsdk:"storage_emulation_type"`
	SwitchEmulationType  types.String `tfsdk:"switch_emulation_type"`
	SwitchName           types.String `tfsdk:"switch_name"`
	VNCEnabled           types.Bool   `tfsdk:"vnc_enabled"`
	VNCPort              types.Int64  `tfsdk:"vnc_port"`
	VNCResolution        types.String `tfsdk:"vnc_resolution"`
	StartOnCreate        types.Bool   `tfsdk:"start_on_create"`
}

func (r *VMResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm"
}

func (r *VMResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceStr := []planmodifier.String{stringplanmodifier.RequiresReplace()}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve virtual machine. CPU and RAM changes require the VM to be shut off.",
		Attributes: map[string]schema.Attribute{
			"rid": schema.Int64Attribute{
				MarkdownDescription: "The VM identifier (RID) to assign. Must be unique on the Sylve node. Changing it recreates the VM.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the virtual machine.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the virtual machine.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
			},
			"cpu_sockets": schema.Int64Attribute{
				MarkdownDescription: "Number of CPU sockets.",
				Required:            true,
			},
			"cpu_cores": schema.Int64Attribute{
				MarkdownDescription: "Number of CPU cores per socket.",
				Required:            true,
			},
			"cpu_threads": schema.Int64Attribute{
				MarkdownDescription: "Number of CPU threads per core.",
				Required:            true,
			},
			"ram": schema.Int64Attribute{
				MarkdownDescription: "Amount of RAM in bytes allocated to the VM.",
				Required:            true,
			},
			"time_offset": schema.StringAttribute{
				MarkdownDescription: "Guest clock base: `utc` or `localtime`. Changing it recreates the VM.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("utc"),
				PlanModifiers:       replaceStr,
			},
			"iso": schema.StringAttribute{
				MarkdownDescription: "UUID of an existing completed Utilities download to attach as installation media. Use the download's `uuid`, not its filename. Changing it recreates the VM.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				PlanModifiers:       replaceStr,
			},
			"storage_pool": schema.StringAttribute{
				MarkdownDescription: "ZFS pool (as registered in Sylve) that holds the VM's disk. Required when `storage_type` is `raw` or `zvol`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"storage_size": schema.Int64Attribute{
				MarkdownDescription: "Size in bytes of the VM's disk. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"storage_type": schema.StringAttribute{
				MarkdownDescription: "Disk type: `raw`, `zvol`, `image`, `filesystem` or `none`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"storage_emulation_type": schema.StringAttribute{
				MarkdownDescription: "Disk controller emulation: `virtio-blk`, `virtio-9p`, `ahci-hd`, `ahci-cd` or `nvme`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"switch_name": schema.StringAttribute{
				MarkdownDescription: "Standard switch for the VM's first interface. When omitted, the non-private switch with the lowest ID is used, so the VM is reachable on the LAN. Set a host-only (private) switch to isolate it. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       replaceStr,
			},
			"switch_emulation_type": schema.StringAttribute{
				MarkdownDescription: "Network adapter emulation type to configure when creating the VM: `virtio` or `e1000`. Defaults to `virtio`. Changing it recreates the VM.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("virtio"),
				PlanModifiers:       replaceStr,
			},
			"vnc_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether to expose a VNC console. Defaults to `false`. Changing it recreates the VM.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"vnc_port": schema.Int64Attribute{
				MarkdownDescription: "VNC port (1-65535). Required when `vnc_enabled` is `true`. Changing it recreates the VM.",
				Optional:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"vnc_resolution": schema.StringAttribute{
				MarkdownDescription: "VNC display resolution, such as `640x480`. Sylve requires a resolution when VNC is enabled. Defaults to `640x480`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("640x480"),
				PlanModifiers:       replaceStr,
			},
			"start_on_create": schema.BoolAttribute{
				MarkdownDescription: "Whether to start the VM after it is created. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
		},
	}
}

func (r *VMResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, "Resource", &resp.Diagnostics)
}

func (r *VMResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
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

	createReq := &client.VMCreateRequest{
		RID:                  uint(data.RID.ValueInt64()),
		Name:                 data.Name.ValueString(),
		Description:          data.Description.ValueString(),
		CPUSockets:           data.CPUSockets.ValueInt64(),
		CPUCores:             data.CPUCores.ValueInt64(),
		CPUThreads:           data.CPUThreads.ValueInt64(),
		RAM:                  data.RAM.ValueInt64(),
		TimeOffset:           data.TimeOffset.ValueString(),
		ISO:                  data.ISO.ValueString(),
		StoragePool:          data.StoragePool.ValueString(),
		StorageSize:          data.StorageSize.ValueInt64(),
		StorageType:          data.StorageType.ValueString(),
		StorageEmulationType: data.StorageEmulationType.ValueString(),
		SwitchEmulationType:  data.SwitchEmulationType.ValueString(),
		SwitchName:           firstSwitch,
		VNCEnabled:           data.VNCEnabled.ValueBool(),
		VNCPort:              data.VNCPort.ValueInt64(),
		VNCResolution:        data.VNCResolution.ValueString(),
	}

	if err := r.client.CreateVM(createReq); err != nil {
		resp.Diagnostics.AddError("Error creating VM", err.Error())
		return
	}

	if err := r.client.SetVMSerialConsole(createReq.RID, true); err != nil {
		resp.Diagnostics.AddError("Error enabling serial console", err.Error())
		return
	}

	if data.StartOnCreate.ValueBool() {
		if err := r.client.StartVM(createReq.RID); err != nil {
			resp.Diagnostics.AddError("Error starting VM after creation", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMResourceModel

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

	data.RID = types.Int64Value(int64(vm.RID))
	data.Name = types.StringValue(vm.Name)
	data.Description = types.StringValue(vm.Description)
	data.CPUSockets = types.Int64Value(vm.CPUSockets)
	data.CPUCores = types.Int64Value(vm.CPUCores)
	data.CPUThreads = types.Int64Value(vm.CPUThreads)
	data.RAM = types.Int64Value(vm.RAM)
	data.TimeOffset = types.StringValue(vm.TimeOffset)
	if vm.VNCResolution != "" {
		data.VNCResolution = types.StringValue(vm.VNCResolution)
	}
	data.ISO = types.StringValue("")
	for _, storage := range vm.Storages {
		if storage.Type == "image" && storage.Emulation == "ahci-cd" && storage.DownloadUUID != "" {
			data.ISO = types.StringValue(storage.DownloadUUID)
			break
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state VMResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)

	if resp.Diagnostics.HasError() {
		return
	}

	rid := uint(plan.RID.ValueInt64())

	if !plan.Name.Equal(state.Name) {
		if err := r.client.UpdateVMName(rid, plan.Name.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating VM name", err.Error())
			return
		}
	}

	if !plan.Description.Equal(state.Description) {
		if err := r.client.UpdateVMDescription(rid, plan.Description.ValueString()); err != nil {
			resp.Diagnostics.AddError("Error updating VM description", err.Error())
			return
		}
	}

	if !plan.CPUSockets.Equal(state.CPUSockets) || !plan.CPUCores.Equal(state.CPUCores) || !plan.CPUThreads.Equal(state.CPUThreads) {
		if err := r.client.UpdateVMCPU(rid, plan.CPUSockets.ValueInt64(), plan.CPUCores.ValueInt64(), plan.CPUThreads.ValueInt64()); err != nil {
			resp.Diagnostics.AddError("Error updating VM CPU (the VM must be shut off)", err.Error())
			return
		}
	}

	if !plan.RAM.Equal(state.RAM) {
		if err := r.client.UpdateVMRAM(rid, plan.RAM.ValueInt64()); err != nil {
			resp.Diagnostics.AddError("Error updating VM RAM (the VM must be shut off)", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteVM(uint(data.RID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting VM", err.Error())
		return
	}
}

func (r *VMResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	rid, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid VM RID", fmt.Sprintf("Expected a numeric RID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("rid"), rid)...)
}
