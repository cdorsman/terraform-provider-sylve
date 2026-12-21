package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &VMSnapshotResource{}
	_ resource.ResourceWithConfigure = &VMSnapshotResource{}
)

func NewVMSnapshotResource() resource.Resource {
	return &VMSnapshotResource{}
}

type VMSnapshotResource struct {
	client *client.Client
}

type VMSnapshotResourceModel struct {
	ID          types.Int64  `tfsdk:"id"`
	VMRID       types.Int64  `tfsdk:"vm_rid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	CreatedAt   types.String `tfsdk:"created_at"`
	UpdatedAt   types.String `tfsdk:"updated_at"`
}

func (r *VMSnapshotResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_snapshot"
}

func (r *VMSnapshotResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a crash-consistent ZFS snapshot of a Sylve virtual machine.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric snapshot ID assigned by Sylve.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"vm_rid": schema.Int64Attribute{
				MarkdownDescription: "The RID of the VM to snapshot. Changing it recreates the snapshot.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The snapshot name. Changing it recreates the snapshot.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the snapshot. Changing it recreates the snapshot.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"created_at": schema.StringAttribute{
				MarkdownDescription: "The timestamp when Sylve created the snapshot.",
				Computed:            true,
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "The timestamp when Sylve last updated the snapshot.",
				Computed:            true,
			},
		},
	}
}

func (r *VMSnapshotResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, "Resource", &resp.Diagnostics)
}

func (r *VMSnapshotResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMSnapshotResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	snapshot, err := r.client.CreateVMSnapshot(uint(data.VMRID.ValueInt64()), &client.VMSnapshotCreateRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating VM snapshot", err.Error())
		return
	}

	r.setSnapshotState(&data, snapshot)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMSnapshotResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	snapshot, err := r.findSnapshot(uint(data.VMRID.ValueInt64()), uint(data.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM snapshot", err.Error())
		return
	}
	if snapshot == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.setSnapshotState(&data, snapshot)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMSnapshotResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VMSnapshotResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.AddError(
		"Unsupported VM snapshot update",
		"VM snapshots are immutable; changing a snapshot attribute should recreate it.",
	)
}

func (r *VMSnapshotResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMSnapshotResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteVMSnapshot(uint(data.VMRID.ValueInt64()), uint(data.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting VM snapshot", err.Error())
	}
}

func (r *VMSnapshotResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("Invalid VM snapshot ID", fmt.Sprintf("Expected <vm_rid>/<snapshot_id>, got %q.", req.ID))
		return
	}

	rid, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || rid < 1 {
		resp.Diagnostics.AddError("Invalid VM RID", fmt.Sprintf("Expected a positive numeric VM RID, got %q.", parts[0]))
		return
	}

	snapshotID, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || snapshotID < 1 {
		resp.Diagnostics.AddError("Invalid snapshot ID", fmt.Sprintf("Expected a positive numeric snapshot ID, got %q.", parts[1]))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vm_rid"), rid)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), snapshotID)...)
}

func (r *VMSnapshotResource) findSnapshot(rid, snapshotID uint) (*client.VMSnapshot, error) {
	snapshots, err := r.client.ListVMSnapshots(rid)
	if err != nil {
		return nil, err
	}

	for _, snapshot := range snapshots {
		if snapshot.ID == snapshotID {
			return &snapshot, nil
		}
	}

	return nil, nil
}

func (r *VMSnapshotResource) setSnapshotState(data *VMSnapshotResourceModel, snapshot *client.VMSnapshot) {
	data.ID = types.Int64Value(int64(snapshot.ID))
	data.VMRID = types.Int64Value(int64(snapshot.RID))
	data.Name = types.StringValue(snapshot.Name)
	data.Description = types.StringValue(snapshot.Description)
	data.CreatedAt = types.StringValue(snapshot.CreatedAt)
	data.UpdatedAt = types.StringValue(snapshot.UpdatedAt)
}

var (
	_ resource.Resource              = &VMSnapshotRestoreResource{}
	_ resource.ResourceWithConfigure = &VMSnapshotRestoreResource{}
)

func NewVMSnapshotRestoreResource() resource.Resource {
	return &VMSnapshotRestoreResource{}
}

type VMSnapshotRestoreResource struct {
	client *client.Client
}

type VMSnapshotRestoreResourceModel struct {
	VMRID          types.Int64  `tfsdk:"vm_rid"`
	SnapshotID     types.Int64  `tfsdk:"snapshot_id"`
	RestoreTrigger types.String `tfsdk:"restore_trigger"`
}

func (r *VMSnapshotRestoreResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_snapshot_restore"
}

func (r *VMSnapshotRestoreResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Restores a Sylve virtual machine to a snapshot. Changing `restore_trigger` runs the restore action again.",
		Attributes: map[string]schema.Attribute{
			"vm_rid": schema.Int64Attribute{
				MarkdownDescription: "The RID of the VM to restore.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"snapshot_id": schema.Int64Attribute{
				MarkdownDescription: "The snapshot ID to restore.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"restore_trigger": schema.StringAttribute{
				MarkdownDescription: "A value that triggers another restore when changed, for example a timestamp or release identifier.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *VMSnapshotRestoreResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, "Resource", &resp.Diagnostics)
}

func (r *VMSnapshotRestoreResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMSnapshotRestoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.RestoreVMSnapshot(uint(data.VMRID.ValueInt64()), uint(data.SnapshotID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error restoring VM snapshot", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMSnapshotRestoreResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMSnapshotRestoreResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	snapshots, err := r.client.ListVMSnapshots(uint(data.VMRID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM snapshot restore", err.Error())
		return
	}

	for _, snapshot := range snapshots {
		if snapshot.ID == uint(data.SnapshotID.ValueInt64()) {
			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *VMSnapshotRestoreResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state VMSnapshotRestoreResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if !plan.RestoreTrigger.Equal(state.RestoreTrigger) {
		if err := r.client.RestoreVMSnapshot(uint(plan.VMRID.ValueInt64()), uint(plan.SnapshotID.ValueInt64())); err != nil {
			resp.Diagnostics.AddError("Error restoring VM snapshot", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMSnapshotRestoreResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Restoring is an action; destroying this resource only removes the action from Terraform state.
}
