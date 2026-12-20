package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"terraform-provider-sylve/internal/client"
)

// Ensure the implementation satisfies the expected interfaces.
var (
	_ provider.Provider = &sylveProvider{}
)

// New is a helper function to simplify provider server and testing implementation.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &sylveProvider{
			version: version,
		}
	}
}

// sylveProviderModel maps provider schema data to a Go type.
type sylveProviderModel struct {
	Host     types.String `tfsdk:"host"`
	Token    types.String `tfsdk:"token"`
	Username types.String `tfsdk:"username"`
	Password types.String `tfsdk:"password"`
}

// Metadata returns the provider type name.
func (p *sylveProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "sylve"
	resp.Version = p.version
}

// Schema defines the provider-level schema for configuration data.
func (p *sylveProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				MarkdownDescription: "The base URL of the Sylve API (e.g., https://sylve.example.com). Can also be provided via SYLVE_HOST environment variable.",
				Optional:            true,
			},
			"token": schema.StringAttribute{
				MarkdownDescription: "API token for authentication with Sylve API. Can also be provided via SYLVE_TOKEN environment variable. Takes precedence over `username` and `password`.",
				Optional:            true,
				Sensitive:           true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Sylve username used to log in when no `token` is set. Can also be provided via SYLVE_USERNAME environment variable.",
				Optional:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Sylve password used to log in when no `token` is set. Can also be provided via SYLVE_PASSWORD environment variable.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

// Configure prepares a Sylve API client for data sources and resources.
func (p *sylveProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	// Retrieve provider data from configuration
	var config sylveProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// If practitioner provided a configuration value for any of the
	// attributes, it must be a known value.

	if config.Host.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Unknown Sylve API Host",
			"The provider cannot create the Sylve API client as there is an unknown configuration value for the Sylve API host. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SYLVE_HOST environment variable.",
		)
	}

	if config.Token.IsUnknown() {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Unknown Sylve API Token",
			"The provider cannot create the Sylve API client as there is an unknown configuration value for the Sylve API token. "+
				"Either target apply the source of the value first, set the value statically in the configuration, or use the SYLVE_TOKEN environment variable.",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Default values to environment variables, but override
	// with Terraform configuration value if set.

	host := os.Getenv("SYLVE_HOST")
	token := os.Getenv("SYLVE_TOKEN")

	if !config.Host.IsNull() {
		host = config.Host.ValueString()
	}

	if !config.Token.IsNull() {
		token = config.Token.ValueString()
	}

	username := os.Getenv("SYLVE_USERNAME")
	password := os.Getenv("SYLVE_PASSWORD")

	if !config.Username.IsNull() {
		username = config.Username.ValueString()
	}

	if !config.Password.IsNull() {
		password = config.Password.ValueString()
	}

	if config.Username.IsUnknown() || config.Password.IsUnknown() {
		resp.Diagnostics.AddError(
			"Unknown Sylve credentials",
			"The username or password is not known yet. Set it statically or use the SYLVE_USERNAME and SYLVE_PASSWORD environment variables.",
		)
		return
	}

	// If any of the expected configurations are missing, return
	// errors with provider-specific guidance.

	if host == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("host"),
			"Missing Sylve API Host",
			"The provider cannot create the Sylve API client as there is a missing or empty value for the Sylve API host. "+
				"Set the host value in the configuration or use the SYLVE_HOST environment variable. "+
				"If either is already set, ensure the value is not empty.",
		)
	}

	if token == "" && host != "" && username != "" && password != "" {
		loggedIn, err := client.NewClient(host, "").Login(username, password)
		if err != nil {
			resp.Diagnostics.AddError("Unable to log in to Sylve", err.Error())
			return
		}
		token = loggedIn
	}

	if token == "" {
		resp.Diagnostics.AddAttributeError(
			path.Root("token"),
			"Missing Sylve credentials",
			"The provider needs either an API token or a username and password. "+
				"Set `token` (or SYLVE_TOKEN), or set `username` and `password` (or SYLVE_USERNAME and SYLVE_PASSWORD).",
		)
	}

	if resp.Diagnostics.HasError() {
		return
	}

	// Create a new Sylve client using the configuration values
	c := client.NewClient(host, token)

	// Make the Sylve client available during DataSource and Resource
	// type Configure methods.
	resp.DataSourceData = c
	resp.ResourceData = c
}

// DataSources defines the data sources implemented in the provider.
func (p *sylveProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewVMsDataSource,
		NewJailsDataSource,
	}
}

// Resources defines the resources implemented in the provider.
func (p *sylveProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewVMResource,
		NewVMNetworkInterfaceResource,
		NewVMDiskResource,
		NewVMTemplateResource,
		NewVMFromTemplateResource,
		NewUtilityDownloadResource,
		NewVMSnapshotResource,
		NewVMSnapshotRestoreResource,
		NewJailResource,
		NewNetworkObjectResource,
		NewNetworkSwitchResource,
		NewDHCPConfigResource,
		NewDHCPRangeResource,
		NewDHCPStaticLeaseResource,
		NewSystemSettingsResource,
		NewFirewallNATResource,
		NewZFSDatasetResource,
	}
}

type sylveProvider struct {
	version string
}
