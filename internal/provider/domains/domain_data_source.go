package domains

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*domainDataSource)(nil)

func NewDomainDataSource() datasource.DataSource {
	return &domainDataSource{}
}

type domainDataSource struct {
	client *client.Client
}

type domainDataSourceModel struct {
	Name        types.String `tfsdk:"name"`
	MailHosting types.Bool   `tfsdk:"mail_hosting"`
	SSLEnabled  types.Bool   `tfsdk:"ssl_enabled"`
	Pointers    types.Map    `tfsdk:"pointers"`
}

func (d *domainDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain"
}

func (d *domainDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads a single domain from the MXRoute account.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Domain name (e.g. `example.com`).",
				Required:            true,
			},
			"mail_hosting": schema.BoolAttribute{
				MarkdownDescription: "Whether mail hosting is enabled for the domain.",
				Computed:            true,
			},
			"ssl_enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether SSL is provisioned for the domain.",
				Computed:            true,
			},
			"pointers": schema.MapAttribute{
				MarkdownDescription: "Pointer domains targeting this domain, keyed by pointer name. Values are `alias` or `redirect`.",
				Computed:            true,
				ElementType:         types.StringType,
			},
		},
	}
}

func (d *domainDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *domainDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data domainDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	name := data.Name.ValueString()
	dom, err := d.client.GetDomain(ctx, name)
	if err != nil {
		resp.Diagnostics.AddError("Read domain failed", err.Error())
		return
	}
	if dom == nil {
		resp.Diagnostics.AddError("Domain not found", fmt.Sprintf("No domain named %q on the account.", name))
		return
	}

	rawPtrs, err := d.client.ListDomainPointers(ctx, name)
	if err != nil {
		resp.Diagnostics.AddError("List domain pointers failed", err.Error())
		return
	}
	ptrs := make(map[string]string, len(rawPtrs))
	for _, p := range rawPtrs {
		ptrs[p.Pointer] = p.Type
	}
	pointers, diags := types.MapValueFrom(ctx, types.StringType, ptrs)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	data.MailHosting = types.BoolValue(dom.MailHosting)
	data.SSLEnabled = types.BoolValue(dom.SSLEnabled)
	data.Pointers = pointers
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
