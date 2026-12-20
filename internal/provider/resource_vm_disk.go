package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &VMDiskResource{}
	_ resource.ResourceWithConfigure   = &VMDiskResource{}
	_ resource.ResourceWithImportState = &VMDiskResource{}
)

func NewVMDiskResource() resource.Resource {
	return &VMDiskResource{}
}

type VMDiskResource struct {
	client *client.Client
}

type VMDiskResourceModel struct {
	ID                     types.Int64  `tfsdk:"id"`
	VMRID                  types.Int64  `tfsdk:"vm_rid"`
	Name                   types.String `tfsdk:"name"`
	Pool                   types.String `tfsdk:"pool"`
	StorageType            types.String `tfsdk:"storage_type"`
	Size                   types.Int64  `tfsdk:"size"`
	Emulation              types.String `tfsdk:"emulation"`
	BootOrder              types.Int64  `tfsdk:"boot_order"`
	DeleteBackingOnDestroy types.Bool   `tfsdk:"delete_backing_on_destroy"`
	SourceDownloadUUID     types.String `tfsdk:"source_download_uuid"`
}

func (r *VMDiskResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_disk"
}

func (r *VMDiskResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a new raw-file or ZVOL disk attached to a Sylve VM. The VM must be shut off for disk topology changes. Disk size can be increased but not shrunk.",
		Attributes: map[string]schema.Attribute{
			"source_download_uuid": schema.StringAttribute{
				MarkdownDescription: "Optional Sylve utility download UUID (for example a cloud image converted to raw). When set, the disk is created as a writable copy of that image instead of an empty disk. Changing it recreates the attachment.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"id": schema.Int64Attribute{
				MarkdownDescription: "Sylve storage attachment ID.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"vm_rid": schema.Int64Attribute{
				MarkdownDescription: "RID of the VM that owns this disk. Changing it recreates the attachment.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the disk. Can be changed in place.",
				Required:            true,
			},
			"pool": schema.StringAttribute{
				MarkdownDescription: "ZFS pool that stores the disk. Changing it recreates the attachment.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"storage_type": schema.StringAttribute{
				MarkdownDescription: "Backing type: `raw` or `zvol`. Changing it recreates the attachment.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"size": schema.Int64Attribute{
				MarkdownDescription: "Disk capacity in bytes. Increasing the size is supported; shrinking is not.",
				Required:            true,
			},
			"emulation": schema.StringAttribute{
				MarkdownDescription: "Disk controller emulation: `virtio-blk`, `ahci-hd`, or `nvme`.",
				Required:            true,
			},
			"boot_order": schema.Int64Attribute{
				MarkdownDescription: "Optional boot-order index. Sylve assigns one when omitted.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"delete_backing_on_destroy": schema.BoolAttribute{
				MarkdownDescription: "Permanently delete the managed raw file or ZVOL when Terraform destroys this attachment. Defaults to `false`, which detaches the disk but preserves its data.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *VMDiskResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VMDiskResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMDiskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.VMRID.ValueInt64() < 1 {
		resp.Diagnostics.AddAttributeError(path.Root("vm_rid"), "Invalid VM RID", "The VM RID must be a positive integer.")
		return
	}
	if data.Size.ValueInt64() < 1 {
		resp.Diagnostics.AddAttributeError(path.Root("size"), "Invalid disk size", "The disk size must be a positive number of bytes.")
		return
	}
	if data.StorageType.ValueString() != "raw" && data.StorageType.ValueString() != "zvol" {
		resp.Diagnostics.AddAttributeError(path.Root("storage_type"), "Invalid storage type", "A new VM disk must use `raw` or `zvol` storage.")
		return
	}
	if !validVMDiskEmulation(data.Emulation.ValueString()) {
		resp.Diagnostics.AddAttributeError(path.Root("emulation"), "Invalid disk emulation", "Use `virtio-blk`, `ahci-hd`, or `nvme`.")
		return
	}

	var pool = data.Pool.ValueString()
	size := data.Size.ValueInt64()
	if !data.SourceDownloadUUID.IsNull() && !data.SourceDownloadUUID.IsUnknown() && data.SourceDownloadUUID.ValueString() != "" {
		imageRequest := &client.VMStorageFromImageRequest{
			DownloadUUID: data.SourceDownloadUUID.ValueString(),
			Name:         data.Name.ValueString(),
			Pool:         pool,
			StorageType:  data.StorageType.ValueString(),
			Size:         &size,
			Emulation:    data.Emulation.ValueString(),
		}
		if !data.BootOrder.IsNull() && !data.BootOrder.IsUnknown() {
			bootOrder := int(data.BootOrder.ValueInt64())
			imageRequest.BootOrder = &bootOrder
		}

		storage, err := r.client.CreateVMStorageFromImage(uint(data.VMRID.ValueInt64()), imageRequest)
		if err != nil {
			resp.Diagnostics.AddError("Error creating VM disk from image", err.Error())
			return
		}
		if storage.ID < 1 {
			resp.Diagnostics.AddError("Invalid VM disk response", "Sylve returned an invalid storage attachment ID.")
			return
		}

		r.setDiskState(&data, storage)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	attachRequest := &client.VMStorageAttachRequest{
		AttachType:  "new",
		Name:        data.Name.ValueString(),
		Pool:        &pool,
		StorageType: data.StorageType.ValueString(),
		Size:        &size,
		Emulation:   data.Emulation.ValueString(),
	}
	if !data.BootOrder.IsNull() && !data.BootOrder.IsUnknown() {
		bootOrder := int(data.BootOrder.ValueInt64())
		attachRequest.BootOrder = &bootOrder
	}

	storage, err := r.client.AttachVMStorage(uint(data.VMRID.ValueInt64()), attachRequest)
	if err != nil {
		resp.Diagnostics.AddError("Error attaching VM disk", err.Error())
		return
	}
	if storage.ID < 1 {
		resp.Diagnostics.AddError("Invalid VM disk response", "Sylve returned an invalid storage attachment ID.")
		return
	}

	r.setDiskState(&data, storage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMDiskResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	vm, err := r.client.GetVM(uint(data.VMRID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM disk", err.Error())
		return
	}
	for i := range vm.Storages {
		if vm.Storages[i].ID != uint(data.ID.ValueInt64()) {
			continue
		}

		r.setDiskState(&data, &vm.Storages[i])
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *VMDiskResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state VMDiskResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if plan.Size.ValueInt64() < state.Size.ValueInt64() {
		resp.Diagnostics.AddAttributeError(path.Root("size"), "Disk shrinking is not supported", "Increase `size` or keep it at its current value; Sylve does not support shrinking attached disks.")
		return
	}

	update := &client.VMStorageUpdateRequest{}
	if plan.Name.ValueString() != state.Name.ValueString() {
		value := plan.Name.ValueString()
		update.Name = &value
	}
	if plan.Size.ValueInt64() != state.Size.ValueInt64() {
		value := plan.Size.ValueInt64()
		update.Size = &value
	}
	if plan.Emulation.ValueString() != state.Emulation.ValueString() {
		value := plan.Emulation.ValueString()
		update.Emulation = &value
	}
	if !plan.BootOrder.IsNull() && !plan.BootOrder.IsUnknown() &&
		(state.BootOrder.IsNull() || plan.BootOrder.ValueInt64() != state.BootOrder.ValueInt64()) {
		value := int(plan.BootOrder.ValueInt64())
		update.BootOrder = &value
	}

	var storage *client.VMStorage
	if update.Name != nil || update.Size != nil || update.Emulation != nil || update.BootOrder != nil {
		var err error
		storage, err = r.client.UpdateVMStorage(uint(plan.VMRID.ValueInt64()), uint(plan.ID.ValueInt64()), update)
		if err != nil {
			resp.Diagnostics.AddError("Error updating VM disk", err.Error())
			return
		}
	} else {
		storage = &client.VMStorage{
			ID:        uint(plan.ID.ValueInt64()),
			Name:      plan.Name.ValueString(),
			Pool:      plan.Pool.ValueString(),
			Type:      plan.StorageType.ValueString(),
			Size:      plan.Size.ValueInt64(),
			Emulation: plan.Emulation.ValueString(),
			BootOrder: int(plan.BootOrder.ValueInt64()),
		}
	}

	r.setDiskState(&plan, storage)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMDiskResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMDiskResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DetachVMStorage(uint(data.VMRID.ValueInt64()), uint(data.ID.ValueInt64()), data.DeleteBackingOnDestroy.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Error detaching VM disk", err.Error())
	}
}

func (r *VMDiskResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid VM disk ID", fmt.Sprintf("Expected <vm_rid>/<storage_id>, got %q.", req.ID))
		return
	}

	vmRID, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || vmRID < 1 {
		resp.Diagnostics.AddError("Invalid VM RID", fmt.Sprintf("Expected a positive numeric VM RID, got %q.", parts[0]))
		return
	}
	storageID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || storageID < 1 {
		resp.Diagnostics.AddError("Invalid storage ID", fmt.Sprintf("Expected a positive numeric storage ID, got %q.", parts[1]))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vm_rid"), vmRID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), storageID)...)
}

func (r *VMDiskResource) setDiskState(data *VMDiskResourceModel, storage *client.VMStorage) {
	data.ID = types.Int64Value(int64(storage.ID))
	data.Name = types.StringValue(storage.Name)
	data.Pool = types.StringValue(storage.Pool)
	data.StorageType = types.StringValue(storage.Type)
	data.Size = types.Int64Value(storage.Size)
	data.Emulation = types.StringValue(storage.Emulation)
	data.BootOrder = types.Int64Value(int64(storage.BootOrder))
}

func validVMDiskEmulation(value string) bool {
	switch value {
	case "virtio-blk", "ahci-hd", "nvme":
		return true
	default:
		return false
	}
}
