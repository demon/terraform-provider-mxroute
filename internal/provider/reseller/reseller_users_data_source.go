package reseller

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*resellerUsersDataSource)(nil)

func NewResellerUsersDataSource() datasource.DataSource {
	return &resellerUsersDataSource{}
}

type resellerUsersDataSource struct {
	client *client.Client
}

type resellerUsersModel struct {
	Users types.List `tfsdk:"users"`
}

func (d *resellerUsersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_users"
}

func (d *resellerUsersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the usernames of all users under the reseller account. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API.",
		Attributes: map[string]schema.Attribute{
			"users": schema.ListAttribute{
				MarkdownDescription: "Usernames of users under the reseller account.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *resellerUsersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *resellerUsersDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	names, err := d.client.ListResellerUsers(ctx)
	if err != nil {
		resp.Diagnostics.AddError("List reseller users failed", err.Error())
		return
	}

	list, diags := types.ListValueFrom(ctx, types.StringType, names)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &resellerUsersModel{Users: list})...)
}
