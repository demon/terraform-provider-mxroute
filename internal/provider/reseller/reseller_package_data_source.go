package reseller

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*resellerPackageDataSource)(nil)

func NewResellerPackageDataSource() datasource.DataSource {
	return &resellerPackageDataSource{}
}

type resellerPackageDataSource struct {
	client *client.Client
}

type resellerPackageDataSourceModel struct {
	Name            types.String `tfsdk:"name"`
	Quota           types.String `tfsdk:"quota"`
	Domains         types.String `tfsdk:"domains"`
	EmailAccounts   types.String `tfsdk:"email_accounts"`
	EmailForwarders types.String `tfsdk:"email_forwarders"`
	DomainPointers  types.String `tfsdk:"domain_pointers"`
}

func (d *resellerPackageDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_package"
}

func (d *resellerPackageDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a single reseller account package. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Package name.",
				Required:            true,
			},
			"quota": schema.StringAttribute{
				MarkdownDescription: "Mailbox disk quota in GB, or `unlimited`.",
				Computed:            true,
			},
			"domains": schema.StringAttribute{
				MarkdownDescription: "Maximum number of domains, or `unlimited`.",
				Computed:            true,
			},
			"email_accounts": schema.StringAttribute{
				MarkdownDescription: "Maximum number of email accounts, or `unlimited`.",
				Computed:            true,
			},
			"email_forwarders": schema.StringAttribute{
				MarkdownDescription: "Maximum number of email forwarders, or `unlimited`.",
				Computed:            true,
			},
			"domain_pointers": schema.StringAttribute{
				MarkdownDescription: "Maximum number of domain pointers, or `unlimited`.",
				Computed:            true,
			},
		},
	}
}

func (d *resellerPackageDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	d.client = c
}

func (d *resellerPackageDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data resellerPackageDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	pkg, err := d.client.GetResellerPackage(ctx, name)
	if err != nil {
		resp.Diagnostics.AddError("Read reseller package failed", err.Error())
		return
	}
	if pkg == nil {
		resp.Diagnostics.AddError("Reseller package not found", fmt.Sprintf("No package named %q on the reseller account.", name))
		return
	}

	data.Quota, data.Domains, data.EmailAccounts, data.EmailForwarders, data.DomainPointers = settingsToStrings(pkg.Settings)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
