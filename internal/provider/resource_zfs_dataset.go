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
	Name       types.String `tfsdk:"name"`
	Pool       types.String `tfsdk:"pool"`
	Type       types.String `tfsdk:"type"`
	Mountpoint types.String `tfsdk:"mountpoint"`
	QuotaGB    types.Int64  `tfsdk:"quota_gb"`
	Compress   types.String `tfsdk:"compress"`
	Dedup      types.Bool   `tfsdk:"dedup"`
	Encryption types.String `tfsdk:"encryption"`
}

func (r *ZFSDatasetResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_zfs_dataset"
}

func (r *ZFSDatasetResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages ZFS datasets on Sylve.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Name of the ZFS dataset.",
				Required:            true,
			},
			"pool": schema.StringAttribute{
				MarkdownDescription: "Name of the ZFS pool containing the dataset.",
				Required:            true,
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Type of dataset (filesystem, volume, snapshot).",
				Optional:            true,
			},
			"mountpoint": schema.StringAttribute{
				MarkdownDescription: "Mount point for the dataset.",
				Optional:            true,
			},
			"quota_gb": schema.Int64Attribute{
				MarkdownDescription: "Quota in gigabytes for the dataset.",
				Optional:            true,
			},
			"compress": schema.StringAttribute{
				MarkdownDescription: "Compression algorithm (off, lz4, gzip, zstd).",
				Optional:            true,
			},
			"dedup": schema.BoolAttribute{
				MarkdownDescription: "Enable deduplication for the dataset.",
				Optional:            true,
			},
			"encryption": schema.StringAttribute{
				MarkdownDescription: "Encryption method (off, on).",
				Optional:            true,
			},
		},
	}
}

func (r *ZFSDatasetResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ZFSDatasetResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	datasetConfig := map[string]interface{}{
		"name": data.Name.ValueString(),
		"pool": data.Pool.ValueString(),
	}

	if !data.Type.IsNull() {
		datasetConfig["type"] = data.Type.ValueString()
	}

	if !data.Mountpoint.IsNull() {
		datasetConfig["mountpoint"] = data.Mountpoint.ValueString()
	}

	if !data.QuotaGB.IsNull() {
		datasetConfig["quota_gb"] = data.QuotaGB.ValueInt64()
	}

	if !data.Compress.IsNull() {
		datasetConfig["compress"] = data.Compress.ValueString()
	}

	if !data.Dedup.IsNull() {
		datasetConfig["dedup"] = data.Dedup.ValueBool()
	}

	if !data.Encryption.IsNull() {
		datasetConfig["encryption"] = data.Encryption.ValueString()
	}

	// In a real implementation, this would call r.client.CreateZFSDataset(datasetConfig)
	// For now, we'll just set the state

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZFSDatasetResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// In a real implementation, fetch from API
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZFSDatasetResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *ZFSDatasetResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data ZFSDatasetResourceModel

	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)

	if resp.Diagnostics.HasError() {
		return
	}

	// In a real implementation, delete from API
}
