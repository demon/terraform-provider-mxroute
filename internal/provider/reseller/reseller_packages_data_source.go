package reseller

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*resellerPackagesDataSource)(nil)

func NewResellerPackagesDataSource() datasource.DataSource {
	return &resellerPackagesDataSource{}
}

type resellerPackagesDataSource struct {
	client *client.Client
}

type resellerPackagesModel struct {
	Packages types.List `tfsdk:"packages"`
}

func (d *resellerPackagesDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_packages"
}

func (d *resellerPackagesDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the names of all reseller account packages. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API.",
		Attributes: map[string]schema.Attribute{
			"packages": schema.ListAttribute{
				MarkdownDescription: "Package names defined on the reseller account.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *resellerPackagesDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *resellerPackagesDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	names, err := d.client.ListResellerPackages(ctx)
	if err != nil {
		resp.Diagnostics.AddError("List reseller packages failed", err.Error())
		return
	}

	list, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &resellerPackagesModel{Packages: list})...)
}
