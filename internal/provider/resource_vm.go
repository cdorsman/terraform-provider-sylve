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
	Rid         types.String `tfsdk:"rid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	CPUs        types.Int32  `tfsdk:"cpus"`
	RAM         types.Int64  `tfsdk:"ram"`
	Status      types.String `tfsdk:"status"`
	RID         types.Int64  `tfsdk:"disk_id"`
	CPUSockets  types.Int32  `tfsdk:"cpu_sockets"`
	CPUCores    types.Int32  `tfsdk:"cpu_cores"`
	CPUThreads  types.Int32  `tfsdk:"cpu_threads"`
	TimeOffset  types.String `tfsdk:"time_offset"`
}

func (r *VMResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm"
}

func (r *VMResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve virtual machine.",
		Attributes: map[string]schema.Attribute{
			"rid": schema.StringAttribute{
				MarkdownDescription: "The unique resource identifier for the VM.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the virtual machine.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the virtual machine.",
				Optional:            true,
			},
			"disk_id": schema.Int64Attribute{
				MarkdownDescription: "The disk resource ID for the VM storage.",
				Required:            true,
			},
			"cpu_sockets": schema.Int32Attribute{
				MarkdownDescription: "Number of CPU sockets.",
				Required:            true,
			},
			"cpu_cores": schema.Int32Attribute{
				MarkdownDescription: "Number of CPU cores per socket.",
				Required:            true,
			},
			"cpu_threads": schema.Int32Attribute{
				MarkdownDescription: "Number of CPU threads per core.",
				Required:            true,
			},
			"ram": schema.Int64Attribute{
				MarkdownDescription: "Amount of RAM in bytes allocated to the VM.",
				Required:            true,
			},
			"time_offset": schema.StringAttribute{
				MarkdownDescription: "Time offset for the VM (e.g., '0' for UTC).",
				Optional:            true,
			},
			"cpus": schema.Int32Attribute{
				MarkdownDescription: "Number of virtual CPUs (deprecated, use cpu_sockets/cores/threads).",
				Computed:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "The current status of the VM (read-only).",
				Computed:            true,
			},
		},
	}
}

func (r *VMResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VMResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// Set default TimeOffset if not provided
	timeOffset := data.TimeOffset.ValueString()
	if timeOffset == "" {
		timeOffset = "0"
	}

	createReq := &client.VMCreateRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		RID:         uint(data.RID.ValueInt64()),
		CPUSockets:  data.CPUSockets.ValueInt32(),
		CPUCores:    data.CPUCores.ValueInt32(),
		CPUThreads:  data.CPUThreads.ValueInt32(),
		RAM:         data.RAM.ValueInt64(),
		TimeOffset:  timeOffset,
	}

	vm, err := r.client.CreateVM(createReq)
	if err != nil {
		resp.Diagnostics.AddError("Error creating VM", err.Error())
		return
	}

	data.Rid = types.StringValue(vm.Rid)
	data.Name = types.StringValue(vm.Name)
	data.Description = types.StringValue(vm.Description)
	data.CPUSockets = types.Int32Value(vm.CPUSockets)
	data.CPUCores = types.Int32Value(vm.CPUCores)
	data.CPUThreads = types.Int32Value(vm.CPUThreads)
	data.RAM = types.Int64Value(vm.RAM)
	data.Status = types.StringValue(vm.Status)
	data.TimeOffset = types.StringValue(vm.TimeOffset)
	data.RID = types.Int64Value(int64(vm.RID))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	vm, err := r.client.GetVM(data.Rid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM", err.Error())
		return
	}

	data.Name = types.StringValue(vm.Name)
	data.Description = types.StringValue(vm.Description)
	data.CPUSockets = types.Int32Value(vm.CPUSockets)
	data.CPUCores = types.Int32Value(vm.CPUCores)
	data.CPUThreads = types.Int32Value(vm.CPUThreads)
	data.RAM = types.Int64Value(vm.RAM)
	data.Status = types.StringValue(vm.Status)
	data.TimeOffset = types.StringValue(vm.TimeOffset)
	data.RID = types.Int64Value(int64(vm.RID))

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updates := make(map[string]interface{})

	var stateData VMResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &stateData)...)

	if stateData.Name.ValueString() != data.Name.ValueString() {
		updates["name"] = data.Name.ValueString()
	}

	if stateData.Description.ValueString() != data.Description.ValueString() {
		updates["description"] = data.Description.ValueString()
	}

	if !stateData.CPUSockets.Equal(data.CPUSockets) {
		updates["CPUSockets"] = data.CPUSockets.ValueInt32()
	}

	if !stateData.CPUCores.Equal(data.CPUCores) {
		updates["CPUCores"] = data.CPUCores.ValueInt32()
	}

	if !stateData.CPUThreads.Equal(data.CPUThreads) {
		updates["CPUThreads"] = data.CPUThreads.ValueInt32()
	}

	if !stateData.RAM.Equal(data.RAM) {
		updates["RAM"] = data.RAM.ValueInt64()
	}

	if len(updates) == 0 {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	vm, err := r.client.UpdateVM(data.Rid.ValueString(), updates)
	if err != nil {
		resp.Diagnostics.AddError("Error updating VM", err.Error())
		return
	}

	data.Name = types.StringValue(vm.Name)
	data.Description = types.StringValue(vm.Description)
	data.CPUSockets = types.Int32Value(vm.CPUSockets)
	data.CPUCores = types.Int32Value(vm.CPUCores)
	data.CPUThreads = types.Int32Value(vm.CPUThreads)
	data.RAM = types.Int64Value(vm.RAM)
	data.Status = types.StringValue(vm.Status)
	data.TimeOffset = types.StringValue(vm.TimeOffset)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteVM(data.Rid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting VM", err.Error())
		return
	}
}
