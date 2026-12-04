package provider

import (
	"context"
	"os"
	"strings"

	"github.com/ahmedali6/terraform-provider-dokploy/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/function"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = &DokployProvider{}
var _ provider.ProviderWithFunctions = &DokployProvider{}

type DokployProvider struct {
	version string
}

type DokployProviderModel struct {
	Host   types.String `tfsdk:"host"`
	ApiKey types.String `tfsdk:"api_key"`
}

func (p *DokployProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "dokploy"
	resp.Version = p.version
}

func (p *DokployProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"host": schema.StringAttribute{
				Optional:    true,
				Description: "The URL of your Dokploy instance, with or without the trailing /api (e.g., https://dokploy.example.com). Defaults to the DOKPLOY_URL environment variable.",
			},
			"api_key": schema.StringAttribute{
				Optional:    true,
				Sensitive:   true,
				Description: "Your Dokploy API Key. Defaults to the DOKPLOY_API_KEY environment variable.",
			},
		},
	}
}

func (p *DokployProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config DokployProviderModel
	diags := req.Config.Get(ctx, &config)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	if config.Host.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Missing Host Configuration",
			"While configuring the provider, the Host was unknown. This can happen when the value is not yet known.",
		)
	}

	if config.ApiKey.IsUnknown() {
		resp.Diagnostics.AddWarning(
			"Missing API Key Configuration",
			"While configuring the provider, the API Key was unknown. This can happen when the value is not yet known.",
		)
	}

	// Unknown values are only known at apply time; resources get configured
	// again then.
	if config.Host.IsUnknown() || config.ApiKey.IsUnknown() {
		return
	}

	// Same variables as the Dokploy MCP server, so one shell setup serves both.
	host := config.Host.ValueString()
	if host == "" {
		host = os.Getenv("DOKPLOY_URL")
	}
	apiKey := config.ApiKey.ValueString()
	if apiKey == "" {
		apiKey = os.Getenv("DOKPLOY_API_KEY")
	}
	if host == "" {
		resp.Diagnostics.AddAttributeError(path.Root("host"), "Missing Dokploy URL",
			"Set host in the provider block or the DOKPLOY_URL environment variable.")
	}
	if apiKey == "" {
		resp.Diagnostics.AddAttributeError(path.Root("api_key"), "Missing Dokploy API key",
			"Set api_key in the provider block or the DOKPLOY_API_KEY environment variable.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c := client.NewDokployClient(apiBaseURL(host), apiKey)

	// Make client available to resources
	resp.ResourceData = c
	resp.DataSourceData = c
}

func (p *DokployProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewProjectResource,
		NewEnvironmentResource,
		NewApplicationResource,
		NewComposeResource,
		NewDomainResource,
		NewEnvironmentVariablesResource,
		NewSSHKeyResource,
		NewMountResource,
		NewPortResource,
		NewRedirectResource,
		NewRegistryResource,
		NewDestinationResource,
		NewBackupResource,
		NewServerResource,
		NewRedisResource,
		NewPostgresResource,
		NewMySQLResource,
		NewMariaDBResource,
		NewMongoDBResource,
		NewGitlabProviderResource,
		NewBitbucketProviderResource,
		NewGiteaProviderResource,
		NewOrganizationResource,
		NewVolumeBackupResource,
		NewApiKeyResource,
		NewUserPermissionsResource,
		NewAIResource,
		NewCertificateResource,
		NewScheduleResource,
	}
}

func (p *DokployProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewServersDataSource,
		NewGithubProvidersDataSource,
		NewGitlabProvidersDataSource,
		NewBitbucketProvidersDataSource,
		NewGiteaProvidersDataSource,
		NewBackupFilesDataSource,
		NewOrganizationsDataSource,
		NewVolumeBackupsDataSource,
		NewUserDataSource,
		NewUsersDataSource,
		NewAIsDataSource,
		NewAIModelsDataSource,
		NewApplicationDataSource,
		NewApplicationsDataSource,
		NewCertificateDataSource,
		NewCertificatesDataSource,
		NewComposeDataSource,
		NewComposesDataSource,
		NewDeploymentsDataSource,
		NewDestinationDataSource,
		NewDestinationsDataSource,
		NewDockerContainerDataSource,
		NewDockerContainersDataSource,
		NewEnvironmentDataSource,
	}
}

func (p *DokployProvider) Functions(_ context.Context) []func() function.Function {
	return []func() function.Function{}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &DokployProvider{version: version}
	}
}

// apiBaseURL returns the API endpoint of a Dokploy instance, whether its URL
// was given with or without the trailing /api.
func apiBaseURL(host string) string {
	host = strings.TrimRight(host, "/")
	if strings.HasSuffix(host, "/api") {
		return host
	}
	return host + "/api"
}
