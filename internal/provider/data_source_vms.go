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
	ID  types.String `tfsdk:"id"`
	VMs []VMDataModel `tfsdk:"vms"`
}

type VMDataModel struct {
	Rid         types.String `tfsdk:"rid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	CPUs        types.Int32  `tfsdk:"cpus"`
	RAM         types.Int64  `tfsdk:"ram"`
	Status      types.String `tfsdk:"status"`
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
						"rid": schema.StringAttribute{
							MarkdownDescription: "Resource ID of the VM.",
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
						"cpus": schema.Int32Attribute{
							MarkdownDescription: "Number of CPUs.",
							Computed:            true,
						},
						"ram": schema.Int64Attribute{
							MarkdownDescription: "RAM in bytes.",
							Computed:            true,
						},
						"status": schema.StringAttribute{
							MarkdownDescription: "Current status.",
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
			Rid:         types.StringValue(vm.Rid),
			Name:        types.StringValue(vm.Name),
			Description: types.StringValue(vm.Description),
			CPUs:        types.Int32Value(vm.CPUs),
			RAM:         types.Int64Value(vm.RAM),
			Status:      types.StringValue(vm.Status),
		})
	}

	data.ID = types.StringValue("vms")
	data.VMs = vmModels

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
