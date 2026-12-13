package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource              = &ZFSDatasetResource{}
	_ resource.ResourceWithConfigure = &ZFSDatasetResource{}
)

func NewZFSDatasetResource() resource.Resource {
	return &ZFSDatasetResource{}
}

type ZFSDatasetResource struct {
	client *client.Client
}

type ZFSDatasetResourceModel struct {
	GUID       types.String `tfsdk:"guid"`
	Parent     types.String `tfsdk:"parent"`
	Name       types.String `tfsdk:"name"`
	FullName   types.String `tfsdk:"full_name"`
	Mountpoint types.String `tfsdk:"mountpoint"`
	Properties types.Map    `tfsdk:"properties"`
}

func (r *ZFSDatasetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zfs_dataset"
}

func (r *ZFSDatasetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a ZFS filesystem dataset on the Sylve node.",
		Attributes: map[string]schema.Attribute{
			"guid": schema.StringAttribute{
				MarkdownDescription: "The ZFS GUID of the dataset.",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"parent": schema.StringAttribute{
				MarkdownDescription: "Full name of the existing parent dataset, for example `zroot/sylve`. Changing it recreates the dataset.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the dataset below its parent. Changing it recreates the dataset.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"full_name": schema.StringAttribute{
				MarkdownDescription: "The full dataset name (`parent/name`).",
				Computed:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"mountpoint": schema.StringAttribute{
				MarkdownDescription: "The mountpoint of the dataset.",
				Computed:            true,
			},
			"properties": schema.MapAttribute{
				MarkdownDescription: "ZFS properties to set, for example `compression = \"lz4\"` or `quota = \"10G\"`. Removing a key from the configuration does not reset the property on the node.",
				ElementType:         types.StringType,
				Optional:            true,
			},
		},
	}
}

func (r *ZFSDatasetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ZFSDatasetResource) properties(ctx context.Context, data *ZFSDatasetResourceModel) (map[string]string, error) {
	props := map[string]string{}
	if data.Properties.IsNull() {
		return props, nil
	}
	if diags := data.Properties.ElementsAs(ctx, &props, false); diags.HasError() {
		return nil, fmt.Errorf("properties must be a map of strings")
	}
	return props, nil
}

func (r *ZFSDatasetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	props, err := r.properties(ctx, &data)
	if err != nil {
		resp.Diagnostics.AddError("Invalid dataset properties", err.Error())
		return
	}

	err = r.client.CreateZFSFilesystem(&client.ZFSFilesystemRequest{
		Name:       data.Name.ValueString(),
		Parent:     data.Parent.ValueString(),
		Properties: props,
	})
	if err != nil {
		resp.Diagnostics.AddError("Error creating dataset", err.Error())
		return
	}

	fullName := data.Parent.ValueString() + "/" + data.Name.ValueString()
	dataset, err := r.client.FindZFSDataset(fullName)
	if err != nil || dataset == nil {
		resp.Diagnostics.AddError("Error reading dataset after creation", fmt.Sprintf("%v", err))
		return
	}

	data.GUID = types.StringValue(dataset.GUID)
	data.FullName = types.StringValue(dataset.Name)
	data.Mountpoint = types.StringValue(dataset.Mountpoint)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZFSDatasetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	dataset, err := r.client.FindZFSDataset(data.FullName.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error reading dataset", err.Error())
		return
	}
	if dataset == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	data.GUID = types.StringValue(dataset.GUID)
	data.Mountpoint = types.StringValue(dataset.Mountpoint)

	// Only properties managed in the configuration are tracked.
	if !data.Properties.IsNull() {
		props, err := r.properties(ctx, &data)
		if err != nil {
			resp.Diagnostics.AddError("Invalid dataset properties", err.Error())
			return
		}
		for key := range props {
			if p, ok := dataset.Properties[key]; ok {
				props[key] = p.Value
			}
		}
		value, diags := types.MapValueFrom(ctx, types.StringType, props)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		data.Properties = value
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZFSDatasetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	props, err := r.properties(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Invalid dataset properties", err.Error())
		return
	}

	if len(props) > 0 {
		if err := r.client.UpdateZFSFilesystem(state.GUID.ValueString(), props); err != nil {
			resp.Diagnostics.AddError("Error updating dataset", err.Error())
			return
		}
	}

	plan.GUID = state.GUID
	plan.FullName = state.FullName
	plan.Mountpoint = state.Mountpoint

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ZFSDatasetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteZFSFilesystem(data.GUID.ValueString()); err != nil {
		resp.Diagnostics.AddError("Error deleting dataset", err.Error())
	}
}
