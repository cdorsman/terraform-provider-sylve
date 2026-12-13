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
	_ resource.Resource              = &JailResource{}
	_ resource.ResourceWithConfigure = &JailResource{}
)

func NewJailResource() resource.Resource {
	return &JailResource{}
}

type JailResource struct {
	client *client.Client
}

type JailResourceModel struct {
	Ctid        types.String `tfsdk:"ctid"`
	Name        types.String `tfsdk:"name"`
	Description types.String `tfsdk:"description"`
	Hostname    types.String `tfsdk:"hostname"`
	CPUs        types.Int32  `tfsdk:"cpus"`
	RAM         types.Int64  `tfsdk:"ram"`
	Status      types.String `tfsdk:"status"`
}

func (r *JailResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_jail"
}

func (r *JailResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve Jail container.",
		Attributes: map[string]schema.Attribute{
			"ctid": schema.StringAttribute{
				MarkdownDescription: "The unique container ID for the Jail.",
				Computed:            true,
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the Jail.",
				Required:            true,
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "A description of the Jail.",
				Optional:            true,
			},
			"hostname": schema.StringAttribute{
				MarkdownDescription: "The hostname for the Jail.",
				Optional:            true,
			},
			"cpus": schema.Int32Attribute{
				MarkdownDescription: "Number of virtual CPUs allocated to the Jail.",
				Optional:            true,
			},
			"ram": schema.Int64Attribute{
				MarkdownDescription: "Amount of RAM in bytes allocated to the Jail.",
				Optional:            true,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "The current status of the Jail (read-only).",
				Computed:            true,
			},
		},
	}
}

func (r *JailResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *JailResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	createReq := &client.JailCreateRequest{
		Name:        data.Name.ValueString(),
		Description: data.Description.ValueString(),
		Hostname:    data.Hostname.ValueString(),
	}

	if !data.CPUs.IsNull() {
		createReq.CPUs = data.CPUs.ValueInt32()
	}

	if !data.RAM.IsNull() {
		createReq.RAM = data.RAM.ValueInt64()
	}

	jail, err := r.client.CreateJail(createReq)
	if err != nil {
		resp.Diagnostics.AddError("Error creating Jail", err.Error())
		return
	}

	data.Ctid = types.StringValue(fmt.Sprintf("%d", jail.CTID))
	data.Name = types.StringValue(jail.Name)
	data.Description = types.StringValue(jail.Description)
	data.Hostname = types.StringValue(jail.Hostname)
	data.CPUs = types.Int32Value(jail.CPUs)
	data.RAM = types.Int64Value(jail.RAM)
	data.Status = types.StringValue(jail.Status)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JailResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	jail, err := r.client.GetJail(data.Ctid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading Jail", err.Error())
		return
	}

	data.Name = types.StringValue(jail.Name)
	data.Description = types.StringValue(jail.Description)
	data.Hostname = types.StringValue(jail.Hostname)
	data.CPUs = types.Int32Value(jail.CPUs)
	data.RAM = types.Int64Value(jail.RAM)
	data.Status = types.StringValue(jail.Status)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JailResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	updates := make(map[string]interface{})

	var stateData JailResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &stateData)...)

	if stateData.Name.ValueString() != data.Name.ValueString() {
		updates["name"] = data.Name.ValueString()
	}

	if stateData.Description.ValueString() != data.Description.ValueString() {
		updates["description"] = data.Description.ValueString()
	}

	if stateData.Hostname.ValueString() != data.Hostname.ValueString() {
		updates["hostname"] = data.Hostname.ValueString()
	}

	if !stateData.CPUs.Equal(data.CPUs) {
		updates["cpus"] = data.CPUs.ValueInt32()
	}

	if !stateData.RAM.Equal(data.RAM) {
		updates["ram"] = data.RAM.ValueInt64()
	}

	if len(updates) == 0 {
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	jail, err := r.client.UpdateJail(data.Ctid.ValueString(), updates)
	if err != nil {
		resp.Diagnostics.AddError("Error updating Jail", err.Error())
		return
	}

	data.Name = types.StringValue(jail.Name)
	data.Description = types.StringValue(jail.Description)
	data.Hostname = types.StringValue(jail.Hostname)
	data.CPUs = types.Int32Value(jail.CPUs)
	data.RAM = types.Int64Value(jail.RAM)
	data.Status = types.StringValue(jail.Status)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *JailResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data JailResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	err := r.client.DeleteJail(data.Ctid.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error deleting Jail", err.Error())
		return
	}
}
