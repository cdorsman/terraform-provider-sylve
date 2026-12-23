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
	ID    types.String    `tfsdk:"id"`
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
	d.client = configureClient(req.ProviderData, "Data Source", &resp.Diagnostics)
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
	Hostname    types.String `tfsdk:"hostname"`
	IPv4        types.String `tfsdk:"ipv4"`
	Netmask     types.String `tfsdk:"netmask"`
	Gateway     types.String `tfsdk:"gateway"`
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
						"hostname": schema.StringAttribute{
							MarkdownDescription: "Hostname from the cloud-init `local-hostname`, or the VM name when none is set. Null when the VM has no cloud-init meta-data.",
							Computed:            true,
						},
						"ipv4": schema.StringAttribute{
							MarkdownDescription: "IPv4 address without prefix. Taken from the QEMU Guest Agent when the VM is running and the agent responds, otherwise from the static cloud-init network config. Null when neither is available.",
							Computed:            true,
						},
						"netmask": schema.StringAttribute{
							MarkdownDescription: "Dotted netmask of `ipv4`, for example `255.255.255.0`. Null when `ipv4` is null or the netmask is unknown.",
							Computed:            true,
						},
						"gateway": schema.StringAttribute{
							MarkdownDescription: "IPv4 default gateway from the cloud-init network config. Null when none is set.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *VMsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, "Data Source", &resp.Diagnostics)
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
		// The list response omits cloud-init data, so each VM is fetched for its network config.
		detail, err := d.client.GetVM(vm.RID)
		if err != nil {
			resp.Diagnostics.AddError("Error reading VM", fmt.Sprintf("VM %d: %s", vm.RID, err))
			return
		}

		ipv4 := VMIPv4{}
		parsed, err := ParseVMIPv4(detail.CloudInitNetworkConfig, detail.CloudInitMetaData)
		if err != nil {
			resp.Diagnostics.AddWarning("Cannot parse cloud-init settings", fmt.Sprintf("VM %d: %s", vm.RID, err))
		} else {
			ipv4 = parsed
		}

		// The guest agent reports the live address, which also covers DHCP. It only
		// answers while the VM runs with an agent installed, so errors keep the cloud-init values.
		if info, err := d.client.GetVMGuestAgent(vm.RID); err == nil {
			if address, netmask := GuestIPv4(info); address != "" {
				ipv4.Address = address
				ipv4.Netmask = netmask
			}
		}

		hostname := ipv4.Hostname
		if hostname == "" {
			hostname = vm.Name
		}

		vmModels = append(vmModels, VMDataModel{
			Rid:         types.Int64Value(int64(vm.RID)),
			Name:        types.StringValue(vm.Name),
			Description: types.StringValue(vm.Description),
			CPUs:        types.Int64Value(vm.CPUSockets * vm.CPUCores * vm.CPUThreads),
			RAM:         types.Int64Value(vm.RAM),
			State:       types.Int64Value(vm.State),
			Hostname:    types.StringValue(hostname),
			IPv4:        nullableString(ipv4.Address),
			Netmask:     nullableString(ipv4.Netmask),
			Gateway:     nullableString(ipv4.Gateway),
		})
	}

	data.ID = types.StringValue("vms")
	data.VMs = vmModels

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
