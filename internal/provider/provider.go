package provider

import (
	"context"
	"os"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/provider/domains"
	"github.com/demon/terraform-provider-mxroute/internal/provider/reseller"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = (*mxrouteProvider)(nil)

type mxrouteProvider struct {
	version string
}

type providerModel struct {
	Server   types.String `tfsdk:"server"`
	Username types.String `tfsdk:"username"`
	APIKey   types.String `tfsdk:"apikey"`
}

func (p *mxrouteProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "mxroute"
	resp.Version = p.version
}

func (p *mxrouteProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages domains on an MXRoute email hosting account.",
		Attributes: map[string]schema.Attribute{
			"server": schema.StringAttribute{
				MarkdownDescription: "Mail server hostname (e.g. `eagle.mxlogin.com`). May also be set via `MXROUTE_SERVER`.",
				Optional:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "DirectAdmin username. May also be set via `MXROUTE_USERNAME`.",
				Optional:            true,
			},
			"apikey": schema.StringAttribute{
				MarkdownDescription: "API key from `panel.mxroute.com/api-keys.php`. May also be set via `MXROUTE_APIKEY`.",
				Optional:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *mxrouteProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var data providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	server := getEnvOrFallback("MXROUTE_SERVER", data.Server.ValueString())
	username := getEnvOrFallback("MXROUTE_USERNAME", data.Username.ValueString())
	apiKey := getEnvOrFallback("MXROUTE_APIKEY", data.APIKey.ValueString())

	if server == "" {
		resp.Diagnostics.AddError("Missing server", "Set the `server` attribute or `MXROUTE_SERVER`.")
	}
	if username == "" {
		resp.Diagnostics.AddError("Missing username", "Set the `username` attribute or `MXROUTE_USERNAME`.")
	}
	if apiKey == "" {
		resp.Diagnostics.AddError("Missing apikey", "Set the `apikey` attribute or `MXROUTE_APIKEY`.")
	}
	if resp.Diagnostics.HasError() {
		return
	}

	c := client.New(server, username, apiKey)
	resp.DataSourceData = c
	resp.ResourceData = c
}

func (p *mxrouteProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		domains.NewCatchAllResource,
		domains.NewDomainResource,
		domains.NewDomainPointerResource,
		domains.NewEmailAccountResource,
		domains.NewEmailForwarderResource,
		domains.NewMailHostingResource,
		domains.NewSpamBlacklistEntryResource,
		domains.NewSpamSettingsResource,
		domains.NewSpamWhitelistEntryResource,
		reseller.NewResellerPackageResource,
		reseller.NewResellerUserResource,
	}
}

func (p *mxrouteProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		domains.NewDNSDataSource,
		domains.NewDomainDataSource,
		domains.NewDomainsDataSource,
		domains.NewDomainPointersDataSource,
		domains.NewEmailAccountsDataSource,
		domains.NewEmailForwardersDataSource,
		domains.NewSpamBlacklistDataSource,
		domains.NewSpamWhitelistDataSource,
		NewQuotaDataSource,
		NewQuotaEmailDataSource,
		NewVerificationKeyDataSource,
		reseller.NewResellerPackageDataSource,
		reseller.NewResellerPackagesDataSource,
		reseller.NewResellerUserDataSource,
		reseller.NewResellerUsersDataSource,
	}
}

func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &mxrouteProvider{version: version}
	}
}

func getEnvOrFallback(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
