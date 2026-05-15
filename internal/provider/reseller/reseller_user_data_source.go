package reseller

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*resellerUserDataSource)(nil)

func NewResellerUserDataSource() datasource.DataSource {
	return &resellerUserDataSource{}
}

type resellerUserDataSource struct {
	client *client.Client
}

type resellerUserDataSourceModel struct {
	Username       types.String  `tfsdk:"username"`
	Email          types.String  `tfsdk:"email"`
	Domain         types.String  `tfsdk:"domain"`
	Package        types.String  `tfsdk:"package"`
	Suspended      types.Bool    `tfsdk:"suspended"`
	QuotaLimit     types.Int64   `tfsdk:"quota_limit"`
	QuotaUsed      types.Float64 `tfsdk:"quota_used"`
	QuotaUnlimited types.Bool    `tfsdk:"quota_unlimited"`
}

func (d *resellerUserDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_user"
}

func (d *resellerUserDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a single user under the reseller account. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "DirectAdmin username.",
				Required:            true,
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Contact email address.",
				Computed:            true,
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Primary domain attached to the user.",
				Computed:            true,
			},
			"package": schema.StringAttribute{
				MarkdownDescription: "Name of the package assigned to the user.",
				Computed:            true,
			},
			"suspended": schema.BoolAttribute{
				MarkdownDescription: "Whether the user is suspended.",
				Computed:            true,
			},
			"quota_limit": schema.Int64Attribute{
				MarkdownDescription: "Quota limit in MB. `null` when the user has unlimited quota.",
				Computed:            true,
			},
			"quota_used": schema.Float64Attribute{
				MarkdownDescription: "Current quota usage in MB.",
				Computed:            true,
			},
			"quota_unlimited": schema.BoolAttribute{
				MarkdownDescription: "Whether the user has an unlimited quota.",
				Computed:            true,
			},
		},
	}
}

func (d *resellerUserDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *resellerUserDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data resellerUserDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	username := data.Username.ValueString()
	user, err := d.client.GetResellerUser(ctx, username)
	if err != nil {
		resp.Diagnostics.AddError("Read reseller user failed", err.Error())
		return
	}
	if user == nil {
		resp.Diagnostics.AddError("Reseller user not found", fmt.Sprintf("No user named %q on the reseller account.", username))
		return
	}

	data.Email = types.StringValue(user.Email)
	data.Domain = types.StringValue(user.Domain)
	data.Package = types.StringValue(user.Package)
	data.Suspended = types.BoolValue(user.Suspended)
	data.QuotaLimit = quotaLimitInt(user.Quota.Limit)
	data.QuotaUsed = types.Float64Value(user.Quota.Used)
	data.QuotaUnlimited = types.BoolValue(user.Quota.Unlimited)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func quotaLimitInt(v *int64) types.Int64 {
	if v == nil {
		return types.Int64Null()
	}
	return types.Int64Value(*v)
}
