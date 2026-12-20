package provider

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

var (
	_ resource.Resource                = &VMTemplateResource{}
	_ resource.ResourceWithConfigure   = &VMTemplateResource{}
	_ resource.ResourceWithImportState = &VMTemplateResource{}
)

func NewVMTemplateResource() resource.Resource {
	return &VMTemplateResource{}
}

type VMTemplateResource struct {
	client *client.Client
}

type VMTemplateResourceModel struct {
	ID                     types.Int64  `tfsdk:"id"`
	Name                   types.String `tfsdk:"name"`
	SourceVMRID            types.Int64  `tfsdk:"source_vm_rid"`
	SourceVMName           types.String `tfsdk:"source_vm_name"`
	CloudInitUserData      types.String `tfsdk:"cloud_init_user_data"`
	CloudInitMetaData      types.String `tfsdk:"cloud_init_meta_data"`
	CloudInitNetworkConfig types.String `tfsdk:"cloud_init_network_config"`
}

func (r *VMTemplateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vm_template"
}

func (r *VMTemplateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Captures a stopped VM as a Sylve VM template. Template creation waits up to one hour for Sylve's asynchronous capture task to finish. Deleting this resource deletes the template and its backing datasets.",
		Attributes: map[string]schema.Attribute{
			"id": schema.Int64Attribute{
				MarkdownDescription: "The numeric template ID assigned by Sylve.",
				Computed:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				MarkdownDescription: "The unique name of the VM template.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"source_vm_rid": schema.Int64Attribute{
				MarkdownDescription: "RID of the stopped VM to capture. Changing it recreates the template.",
				Required:            true,
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"source_vm_name": schema.StringAttribute{
				MarkdownDescription: "Name of the source VM recorded by Sylve.",
				Computed:            true,
			},
			"cloud_init_user_data": schema.StringAttribute{
				MarkdownDescription: "Cloud-init user data written to the source VM before capture, so every VM cloned from this template inherits it. Set together with `cloud_init_meta_data`. Changing it recreates the template and writes the source VM's cloud-init settings.",
				Optional:            true,
				Sensitive:           true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"cloud_init_meta_data": schema.StringAttribute{
				MarkdownDescription: "Cloud-init metadata written to the source VM before capture. Set together with `cloud_init_user_data`. Changing it recreates the template.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"cloud_init_network_config": schema.StringAttribute{
				MarkdownDescription: "Cloud-init network config written to the source VM before capture. Clones inherit it unless `sylve_vm_from_template` sets its own. Changing it recreates the template.",
				Optional:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *VMTemplateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *VMTemplateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data VMTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.SourceVMRID.ValueInt64() < 1 {
		resp.Diagnostics.AddAttributeError(
			path.Root("source_vm_rid"),
			"Invalid source VM RID",
			"The source VM RID must be a positive integer.",
		)
		return
	}

	sourceRID := uint(data.SourceVMRID.ValueInt64())
	existing, err := r.findTemplateByName(data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Error checking for existing VM template", err.Error())
		return
	}
	if existing != nil {
		if err := validateTemplateSource(existing, data.Name.ValueString(), sourceRID); err != nil {
			resp.Diagnostics.AddError(
				"VM template name already exists",
				err.Error(),
			)
			return
		}

		r.setTemplateState(&data, existing)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	if isKnownString(data.CloudInitUserData) || isKnownString(data.CloudInitMetaData) || isKnownString(data.CloudInitNetworkConfig) {
		if err := updateVMCloudInit(r.client, sourceRID, data.CloudInitUserData, data.CloudInitMetaData, data.CloudInitNetworkConfig); err != nil {
			resp.Diagnostics.AddError("Error writing cloud-init to source VM", err.Error())
			return
		}
	}

	task, err := r.client.CaptureVMTemplate(sourceRID, &client.VMTemplateCaptureRequest{Name: data.Name.ValueString()})
	if err != nil {
		resp.Diagnostics.AddError("Error starting VM template capture", err.Error())
		return
	}
	if task == nil || task.TaskID == 0 {
		resp.Diagnostics.AddError("Invalid VM template capture response", "Sylve did not return a valid lifecycle task ID.")
		return
	}

	template, err := r.waitForTemplate(ctx, data.Name.ValueString(), sourceRID, task.TaskID)
	if err != nil {
		resp.Diagnostics.AddError("Error waiting for VM template capture", err.Error())
		return
	}

	r.setTemplateState(&data, template)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMTemplateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data VMTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	template, err := r.client.GetVMTemplate(uint(data.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("Error reading VM template", err.Error())
		return
	}
	if template == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.setTemplateState(&data, template)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *VMTemplateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan VMTemplateResourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *VMTemplateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data VMTemplateResourceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.DeleteVMTemplate(uint(data.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("Error deleting VM template", err.Error())
	}
}

func (r *VMTemplateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id < 1 {
		resp.Diagnostics.AddError("Invalid VM template ID", fmt.Sprintf("Expected a positive numeric ID, got %q.", req.ID))
		return
	}

	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}

func (r *VMTemplateResource) findTemplateByName(name string) (*client.VMTemplate, error) {
	templates, err := r.client.ListVMTemplates()
	if err != nil {
		return nil, err
	}

	for _, summary := range templates {
		if summary.Name != name {
			continue
		}

		return r.client.GetVMTemplate(summary.ID)
	}

	return nil, nil
}

func validateTemplateSource(template *client.VMTemplate, name string, sourceRID uint) error {
	if template == nil || template.SourceVMRID == sourceRID {
		return nil
	}

	return fmt.Errorf("template %q already exists for source VM RID %d, not requested RID %d", name, template.SourceVMRID, sourceRID)
}

func (r *VMTemplateResource) waitForTemplate(ctx context.Context, name string, sourceRID, taskID uint) (*client.VMTemplate, error) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	timeout := time.NewTimer(time.Hour)
	defer timeout.Stop()

	for {
		task, err := r.client.GetLifecycleTask(taskID)
		if err != nil {
			return nil, fmt.Errorf("reading capture task %d: %w", taskID, err)
		}

		switch task.Status {
		case "queued", "running":
		case "failed":
			reason := task.Error
			if reason == "" {
				reason = task.Message
			}
			if reason == "" {
				reason = "Sylve reported that the capture task failed."
			}
			return nil, fmt.Errorf("capture task %d failed: %s", taskID, reason)
		case "success":
			template, err := r.findTemplateByName(name)
			if err != nil {
				return nil, fmt.Errorf("checking for completed template: %w", err)
			}
			if template != nil {
				if template.SourceVMRID != sourceRID {
					return nil, fmt.Errorf("template %q completed with source VM RID %d, expected %d", name, template.SourceVMRID, sourceRID)
				}
				return template, nil
			}
		default:
			return nil, fmt.Errorf("capture task %d returned unexpected status %q", taskID, task.Status)
		}

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-timeout.C:
			return nil, fmt.Errorf("timed out after one hour waiting for capture task %d", taskID)
		case <-ticker.C:
		}
	}
}

func (r *VMTemplateResource) setTemplateState(data *VMTemplateResourceModel, template *client.VMTemplate) {
	data.ID = types.Int64Value(int64(template.ID))
	data.Name = types.StringValue(template.Name)
	data.SourceVMRID = types.Int64Value(int64(template.SourceVMRID))
	data.SourceVMName = types.StringValue(template.SourceVMName)
}
