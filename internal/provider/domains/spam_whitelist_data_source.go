package domains

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*spamWhitelistDataSource)(nil)

func NewSpamWhitelistDataSource() datasource.DataSource {
	return &spamWhitelistDataSource{}
}

type spamWhitelistDataSource struct {
	client *client.Client
}

type spamWhitelistModel struct {
	Domain  types.String `tfsdk:"domain"`
	Entries types.List   `tfsdk:"entries"`
}

func (d *spamWhitelistDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_spam_whitelist"
}

func (d *spamWhitelistDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists the spam whitelist entries for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain whose whitelist should be listed.",
				Required:            true,
			},
			"entries": schema.ListAttribute{
				MarkdownDescription: "Whitelisted email addresses or wildcard patterns.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *spamWhitelistDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *spamWhitelistDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data spamWhitelistModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	entries, err := d.client.ListSpamWhitelist(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("List spam whitelist failed", err.Error())
		return
	}

	list, diags := types.ListValueFrom(ctx, types.StringType, entries)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Entries = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
