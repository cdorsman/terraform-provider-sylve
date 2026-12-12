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
	_ datasource.DataSource              = &JailsDataSource{}
	_ datasource.DataSourceWithConfigure = &JailsDataSource{}
)

func NewJailsDataSource() datasource.DataSource {
	return &JailsDataSource{}
}

type JailsDataSource struct {
	client *client.Client
}

type JailsDataSourceModel struct {
	ID    types.String `tfsdk:"id"`
	Jails []JailDataModel `tfsdk:"jails"`
}

type JailDataModel struct {
	Ctid        types.Int64  `tfsdk:"ctid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Hostname    types.String `tfsdk:"hostname"`
	Cores       types.Int64  `tfsdk:"cores"`
	Memory      types.Int64  `tfsdk:"memory"`
	Type        types.String `tfsdk:"type"`
}

func (d *JailsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jails"
}

func (d *JailsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Retrieves a list of all jails in Sylve.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				MarkdownDescription: "Placeholder identifier.",
				Computed:            true,
			},
			"jails": schema.ListNestedAttribute{
				MarkdownDescription: "List of jails.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"ctid": schema.Int64Attribute{
							MarkdownDescription: "Container ID (CTID) of the jail.",
							Computed:            true,
						},
						"name": schema.StringAttribute{
							MarkdownDescription: "Name of the jail.",
							Computed:            true,
						},
						"description": schema.StringAttribute{
							MarkdownDescription: "Description of the jail.",
							Computed:            true,
						},
						"hostname": schema.StringAttribute{
							MarkdownDescription: "Hostname of the jail.",
							Computed:            true,
						},
						"cores": schema.Int64Attribute{
							MarkdownDescription: "CPU core limit (0 when no resource limits are set).",
							Computed:            true,
						},
						"memory": schema.Int64Attribute{
							MarkdownDescription: "Memory limit in bytes (0 when no resource limits are set).",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Jail type: `freebsd` or `linux`.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *JailsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *JailsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data JailsDataSourceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	jails, err := d.client.ListJails()
	if err != nil {
		resp.Diagnostics.AddError("Error reading jails", err.Error())
		return
	}

	var jailModels []JailDataModel
	for _, jail := range jails {
		jailModels = append(jailModels, JailDataModel{
			Ctid:        types.Int64Value(int64(jail.CTID)),
			Name:        types.StringValue(jail.Name),
			Description: types.StringValue(jail.Description),
			Hostname:    types.StringValue(jail.Hostname),
			Cores:       types.Int64Value(jail.Cores),
			Memory:      types.Int64Value(jail.Memory),
			Type:        types.StringValue(jail.Type),
		})
	}

	data.ID = types.StringValue("jails")
	data.Jails = jailModels

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
