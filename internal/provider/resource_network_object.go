package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &NetworkObjectResource{}
	_ resource.ResourceWithConfigure   = &NetworkObjectResource{}
	_ resource.ResourceWithImportState = &NetworkObjectResource{}
)

func NewNetworkObjectResource() resource.Resource {
	return &NetworkObjectResource{}
}

type NetworkObjectResource struct {
	client *client.Client
}

type NetworkObjectResourceModel struct {
	ID     types.Int64  `tfsdk:"id"`
	Name   types.String `tfsdk:"name"`
	Type   types.String `tfsdk:"type"`
	Values types.List   `tfsdk:"values"`
}

func (r *NetworkObjectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_network_object"
}

func (r *NetworkObjectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a Sylve network object, a reusable named set of hosts, MAC addresses, networks, ports or other values.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric ID of the network object.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The name of the network object (at most 128 characters).",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "The object type: `Host`, `Mac`, `Network`, `Port`, `Country`, `List`, `FQDN` or `DUID`.",
				Required:            true,
			},
			"values": schema.ListAttribute{
				MarkdownDescription: "The values of the object, for example IP addresses, CIDRs or MAC addresses.",
				ElementType:         types.StringType,
				Required:            true,
			},
		},
	}
}

func (r *NetworkObjectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func objectRequest(ctx context.Context, data *NetworkObjectResourceModel) (*client.NetworkObjectRequest, error) {
	var values []string
	if diags := data.Values.ElementsAs(ctx, &values, false); diags.HasError() {
		return nil, fmt.Errorf("values must be a list of strings")
	}

	return &client.NetworkObjectRequest{
		Name:   data.Name.ValueString(),
		Type:   data.Type.ValueString(),
		Values: values,
	}, nil
}

func (r *NetworkObjectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data NetworkObjectResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, err := objectRequest(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid network object", err.Error())
		return
	}

	id, err := r.client.CreateNetworkObject(body)
	if err != nil {
		resp.Diagnostics.AddError("Error creating network object", err.Error())
		return
	}

	data.ID = types.Int64Value(id)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkObjectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data NetworkObjectResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	object, err := r.client.GetNetworkObject(data.ID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Error reading network object", err.Error())
		return
	}
	if object == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	values, diags := types.ListValueFrom(ctx, types.StringType, object.Values())
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.Name = types.StringValue(object.Name)
	data.Type = types.StringValue(object.Type)
	data.Values = values

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *NetworkObjectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state NetworkObjectResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body, err := objectRequest(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid network object", err.Error())
		return
	}

	if err := r.client.UpdateNetworkObject(state.ID.ValueInt64(), body); err != nil {
		resp.Diagnostics.AddError("Error updating network object", err.Error())
		return
	}

	plan.ID = state.ID

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *NetworkObjectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data NetworkObjectResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteNetworkObject(data.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting network object", err.Error())
	}
}

func (r *NetworkObjectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError("Invalid network object ID", fmt.Sprintf("Expected a numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
