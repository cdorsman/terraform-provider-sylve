package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &UtilityDownloadResource{}
	_ resource.ResourceWithConfigure   = &UtilityDownloadResource{}
	_ resource.ResourceWithImportState = &UtilityDownloadResource{}
)

func NewUtilityDownloadResource() resource.Resource {
	return &UtilityDownloadResource{}
}

type UtilityDownloadResource struct {
	client *client.Client
}

type UtilityDownloadResourceModel struct {
	ID                     types.Int64  `tfsdk:"id"`
	URL                    types.String `tfsdk:"url"`
	Filename               types.String `tfsdk:"filename"`
	DownloadType           types.String `tfsdk:"download_type"`
	StoragePool            types.String `tfsdk:"storage_pool"`
	IgnoreTLS              types.Bool   `tfsdk:"ignore_tls"`
	AutomaticExtraction    types.Bool   `tfsdk:"automatic_extraction"`
	AutomaticRawConversion types.Bool   `tfsdk:"automatic_raw_conversion"`
	Status                 types.String `tfsdk:"status"`
	Path                   types.String `tfsdk:"path"`
	UUID                   types.String `tfsdk:"uuid"`
	Error                  types.String `tfsdk:"error"`
	ExtractedPath          types.String `tfsdk:"extracted_path"`
}

func (r *UtilityDownloadResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_utility_download"
}

func (r *UtilityDownloadResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	replaceString := []planmodifier.String{stringplanmodifier.RequiresReplace()}
	replaceBool := []planmodifier.Bool{boolplanmodifier.RequiresReplace()}

	resp.Schema = schema.Schema{
		MarkdownDescription: "Starts and tracks a file download on the Sylve node using the Utilities API. The URL is fetched by Sylve; deleting this resource asks Sylve to delete the download record and file, subject to Sylve's safety checks.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The download record ID assigned by Sylve.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"url": schema.StringAttribute{
				MarkdownDescription: "HTTP(S), magnet, or readable absolute path to download from on the Sylve node.",
				Required:            true,
				PlanModifiers:       replaceString,
			},
			"filename": schema.StringAttribute{
				MarkdownDescription: "Optional destination filename on Sylve. If omitted, Sylve derives it from the source.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       replaceString,
			},
			"download_type": schema.StringAttribute{
				MarkdownDescription: "Sylve download category: `base-rootfs`, `cloud-init`, or `uncategorized`.",
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString("uncategorized"),
				PlanModifiers:       replaceString,
			},
			"storage_pool": schema.StringAttribute{
				MarkdownDescription: "Optional Sylve storage pool for the downloaded file.",
				Optional:            true,
				Computed:            true,
				PlanModifiers:       replaceString,
			},
			"ignore_tls": schema.BoolAttribute{
				MarkdownDescription: "Whether to ignore TLS certificate errors for an HTTPS source. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       replaceBool,
			},
			"automatic_extraction": schema.BoolAttribute{
				MarkdownDescription: "Whether Sylve should automatically extract supported archives. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       replaceBool,
			},
			"automatic_raw_conversion": schema.BoolAttribute{
				MarkdownDescription: "Whether Sylve should automatically convert supported disk images to raw format. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
				PlanModifiers:       replaceBool,
			},
			"status": schema.StringAttribute{
				MarkdownDescription: "Current Sylve download status, such as `pending`, `processing`, `done`, or `failed`.",
				Computed:            true,
			},
			"path": schema.StringAttribute{
				MarkdownDescription: "Path of the downloaded file on the Sylve node, when available.",
				Computed:            true,
			},
			"uuid": schema.StringAttribute{
				MarkdownDescription: "UUID of the downloaded file, when available.",
				Computed:            true,
			},
			"error": schema.StringAttribute{
				MarkdownDescription: "Download error reported by Sylve, if any.",
				Computed:            true,
			},
			"extracted_path": schema.StringAttribute{
				MarkdownDescription: "Path of the extracted file, when extraction is enabled and complete.",
				Computed:            true,
			},
		},
	}
}

func (r *UtilityDownloadResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *UtilityDownloadResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data UtilityDownloadResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	existing, err := r.FindMatchingDownload(data)
	if err != nil {
		resp.Diagnostics.AddError("Error checking for existing utility download", err.Error())
		return
	}
	if existing != nil {
		if existing.Status == "failed" {
			resp.Diagnostics.AddError(
				"Matching utility download has failed",
				fmt.Sprintf("Sylve already has a failed download for %q (ID %d): %s. Delete that record in Sylve before retrying.", data.URL.ValueString(), existing.ID, existing.Error),
			)
			return
		}
		r.setDownloadState(&data, existing)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	download, err := r.client.CreateUtilityDownload(&client.UtilityDownloadRequest{
		URL:                    data.URL.ValueString(),
		Filename:               optionalString(data.Filename),
		DownloadType:           data.DownloadType.ValueString(),
		StoragePool:            optionalString(data.StoragePool),
		IgnoreTLS:              data.IgnoreTLS.ValueBool(),
		AutomaticExtraction:    data.AutomaticExtraction.ValueBool(),
		AutomaticRawConversion: data.AutomaticRawConversion.ValueBool(),
	})
	if err != nil {
		resp.Diagnostics.AddError("Error starting Sylve utility download", err.Error())
		return
	}

	data.ID = types.Int64Value(download.ID)
	data.Filename = types.StringValue(optionalString(data.Filename))
	data.StoragePool = types.StringValue(optionalString(data.StoragePool))
	data.Status = types.StringValue(download.Status)
	data.Path = types.StringValue(download.Path)
	data.UUID = types.StringValue(download.UUID)
	data.Error = types.StringValue(download.Error)
	data.ExtractedPath = types.StringValue(download.ExtractedPath)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *UtilityDownloadResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data UtilityDownloadResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	downloads, err := r.client.ListUtilityDownloads()
	if err != nil {
		resp.Diagnostics.AddError("Error reading Sylve utility download", err.Error())
		return
	}

	for i := range downloads {
		if downloads[i].ID == data.ID.ValueInt64() {
			if downloads[i].IsUpload {
				resp.Diagnostics.AddError(
					"Invalid utility download record",
					fmt.Sprintf("Sylve record %d is an uploaded file, not a Utilities download.", downloads[i].ID),
				)
				return
			}
			r.setDownloadState(&data, &downloads[i])
			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
			return
		}
	}

	resp.State.RemoveResource(ctx)
}

func (r *UtilityDownloadResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan UtilityDownloadResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *UtilityDownloadResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data UtilityDownloadResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	downloads, err := r.client.ListUtilityDownloads()
	if err != nil {
		resp.Diagnostics.AddError("Error checking Sylve utility download before deletion", err.Error())
		return
	}
	for _, download := range downloads {
		if download.ID != data.ID.ValueInt64() {
			continue
		}
		if download.IsUpload {
			resp.Diagnostics.AddError(
				"Refusing to delete uploaded file",
				fmt.Sprintf("Sylve record %d is an uploaded file, not a Utilities download.", download.ID),
			)
			return
		}
		break
	}

	if err := r.client.DeleteUtilityDownload(data.ID.ValueInt64()); err != nil {
		resp.Diagnostics.AddError("Error deleting Sylve utility download", err.Error())
	}
}

func (r *UtilityDownloadResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id < 1 {
		resp.Diagnostics.AddError("Invalid utility download ID", fmt.Sprintf("Expected a positive numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *UtilityDownloadResource) FindMatchingDownload(data UtilityDownloadResourceModel) (*client.UtilityDownload, error) {
	downloads, err := r.client.ListUtilityDownloads()
	if err != nil {
		return nil, err
	}

	filename := optionalString(data.Filename)
	storagePool := optionalString(data.StoragePool)
	for i := range downloads {
		download := &downloads[i]
		if download.URL != data.URL.ValueString() {
			continue
		}
		if download.IsUpload {
			return nil, fmt.Errorf("URL %q already belongs to uploaded file record %d, not a Utilities download", data.URL.ValueString(), download.ID)
		}
		if download.DownloadType != data.DownloadType.ValueString() ||
			download.IgnoreTLS != data.IgnoreTLS.ValueBool() ||
			download.AutomaticExtraction != data.AutomaticExtraction.ValueBool() ||
			download.AutomaticRawConversion != data.AutomaticRawConversion.ValueBool() {
			return nil, fmt.Errorf("a download for URL %q already exists as ID %d with different options; remove or import that download before changing its settings", data.URL.ValueString(), download.ID)
		}
		if storagePool != "" && download.StoragePool != storagePool {
			return nil, fmt.Errorf("a download for URL %q already exists as ID %d in storage pool %q, not requested pool %q", data.URL.ValueString(), download.ID, download.StoragePool, storagePool)
		}
		if filename != "" && download.Name != filename {
			return nil, fmt.Errorf("a download for URL %q already exists as ID %d with filename %q, not requested filename %q", data.URL.ValueString(), download.ID, download.Name, filename)
		}

		return download, nil
	}

	return nil, nil
}

func (r *UtilityDownloadResource) setDownloadState(data *UtilityDownloadResourceModel, download *client.UtilityDownload) {
	data.ID = types.Int64Value(download.ID)
	data.URL = types.StringValue(download.URL)
	data.Filename = types.StringValue(download.Name)
	data.DownloadType = types.StringValue(download.DownloadType)
	data.StoragePool = types.StringValue(download.StoragePool)
	data.IgnoreTLS = types.BoolValue(download.IgnoreTLS)
	data.AutomaticExtraction = types.BoolValue(download.AutomaticExtraction)
	data.AutomaticRawConversion = types.BoolValue(download.AutomaticRawConversion)
	data.Status = types.StringValue(download.Status)
	data.Path = types.StringValue(download.Path)
	data.UUID = types.StringValue(download.UUID)
	data.Error = types.StringValue(download.Error)
	data.ExtractedPath = types.StringValue(download.ExtractedPath)
}

func optionalString(value types.String) string {
	if value.IsNull() || value.IsUnknown() {
		return ""
	}
	return value.ValueString()
}
