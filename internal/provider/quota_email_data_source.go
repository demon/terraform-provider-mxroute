package provider

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*quotaEmailDataSource)(nil)

func NewQuotaEmailDataSource() datasource.DataSource {
	return &quotaEmailDataSource{}
}

type quotaEmailDataSource struct {
	client *client.Client
}

type quotaEmailModel struct {
	Username types.String `tfsdk:"username"`
	Accounts types.List   `tfsdk:"accounts"`
}

var emailQuotaAccountAttrTypes = map[string]attr.Type{
	"email_address": types.StringType,
	"size_bytes":    types.Int64Type,
	"updated_at":    types.StringType,
}

func emailQuotaAccountObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: emailQuotaAccountAttrTypes}
}

func (d *quotaEmailDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_quota_email"
}

func (d *quotaEmailDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Returns disk usage for each email account on the account, sorted by size (largest first). Refreshed hourly upstream.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "DirectAdmin username for the account.",
				Computed:            true,
			},
			"accounts": schema.ListNestedAttribute{
				MarkdownDescription: "Per-mailbox disk usage, sorted by size descending.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"email_address": schema.StringAttribute{Computed: true, MarkdownDescription: "Full email address."},
						"size_bytes":    schema.Int64Attribute{Computed: true, MarkdownDescription: "Mailbox size in bytes."},
						"updated_at":    schema.StringAttribute{Computed: true, MarkdownDescription: "ISO 8601 timestamp of the last upstream refresh."},
					},
				},
			},
		},
	}
}

func (d *quotaEmailDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *quotaEmailDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	q, err := d.client.GetEmailQuota(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read email quota failed", err.Error())
		return
	}

	elems := make([]attr.Value, 0, len(q.Accounts))
	for _, a := range q.Accounts {
		obj, diags := types.ObjectValue(emailQuotaAccountAttrTypes, map[string]attr.Value{
			"email_address": types.StringValue(a.EmailAddress),
			"size_bytes":    types.Int64Value(a.SizeBytes),
			"updated_at":    types.StringValue(a.UpdatedAt),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elems = append(elems, obj)
	}

	list, diags := types.ListValue(emailQuotaAccountObjectType(), elems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &quotaEmailModel{
		Username: types.StringValue(q.Username),
		Accounts: list,
	})...)
}
