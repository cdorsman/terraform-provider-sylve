package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ datasource.DataSource              = &VMsDataSource{}
	_ datasource.DataSourceWithConfigure = &VMsDataSource{}
)

func NewVMsDataSource() datasource.DataSource {
	return &VMsDataSource{}
}

type VMsDataSource struct {
	client *client.Client
}

type VMsDataSourceModel struct {
	ID  types.String  `tfsdk:"id"`
	VMs []VMDataModel `tfsdk:"vms"`
}

type VMDataModel struct {
	Rid         types.Int64  `tfsdk:"rid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	CPUs        types.Int64  `tfsdk:"cpus"`
	RAM         types.Int64  `tfsdk:"ram"`
	State       types.Int64  `tfsdk:"state"`
}

func (d *VMsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vms"
}

func (d *VMsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves a list of all virtual machines in Sylve.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"vms": schema.ListNestedAttribute{
				MarkdownDescription: "List of virtual machines.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"rid": schema.Int64Attribute{
							MarkdownDescription: "Resource ID (RID) of the VM.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the VM.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Description of the VM.",
							Computed:            true,
						},
						"cpus": schema.Int64Attribute{
							MarkdownDescription: "Total virtual CPUs (sockets x cores x threads).",
							Computed:            true,
						},
						"ram": schema.Int64Attribute{
							MarkdownDescription: "RAM in bytes.",
							Computed:            true,
						},
						"state": schema.Int64Attribute{
							MarkdownDescription: "Numeric power state reported by Sylve.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *VMsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	client, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError(
			"Unexpected Data Source Configure Type",
			fmt.Sprintf("Expected *client.Client, got: %T. Please report this issue to the provider developers.", req.ProviderData),
		)
		return
	}

	d.client = client
}

func (d *VMsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data VMsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	vms, err := d.client.ListVMs()
	if err != nil {
		resp.Diagnostics.AddError("Error reading VMs", err.Error())
		return
	}

	var vmModels []VMDataModel
	for _, vm := range vms {
		vmModels = append(vmModels, VMDataModel{
			Rid:         types.Int64Value(int64(vm.RID)),
			Name:        types.StringValue(vm.Name),
			Description: types.StringValue(vm.Description),
			CPUs:        types.Int64Value(vm.CPUSockets * vm.CPUCores * vm.CPUThreads),
			RAM:         types.Int64Value(vm.RAM),
			State:       types.Int64Value(vm.State),
		})
	}

	data.ID = types.StringValue("vms")
	data.VMs = vmModels

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
