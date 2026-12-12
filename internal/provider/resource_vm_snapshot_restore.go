package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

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
