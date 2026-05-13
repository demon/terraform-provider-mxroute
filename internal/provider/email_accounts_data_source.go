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

var _ datasource.DataSource = (*emailAccountsDataSource)(nil)

func NewEmailAccountsDataSource() datasource.DataSource {
	return &emailAccountsDataSource{}
}

type emailAccountsDataSource struct {
	client *client.Client
}

type emailAccountsModel struct {
	Domain   types.String `tfsdk:"domain"`
	Accounts types.List   `tfsdk:"accounts"`
}

func (d *emailAccountsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_accounts"
}

func emailAccountObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"username":  types.StringType,
			"email":     types.StringType,
			"quota":     types.Int64Type,
			"usage":     types.Float64Type,
			"limit":     types.Int64Type,
			"sent":      types.Int64Type,
			"suspended": types.BoolType,
		},
	}
}

func (d *emailAccountsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all email accounts (mailboxes) configured for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain whose email accounts should be listed.",
				Required:            true,
			},
			"accounts": schema.ListNestedAttribute{
				MarkdownDescription: "Email accounts on the domain.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"username":  schema.StringAttribute{Computed: true, MarkdownDescription: "Local part of the address."},
						"email":     schema.StringAttribute{Computed: true, MarkdownDescription: "Full email address."},
						"quota":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Quota in MB (`0` = unlimited)."},
						"usage":     schema.Float64Attribute{Computed: true, MarkdownDescription: "Current usage in MB."},
						"limit":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Daily send limit."},
						"sent":      schema.Int64Attribute{Computed: true, MarkdownDescription: "Emails sent today."},
						"suspended": schema.BoolAttribute{Computed: true, MarkdownDescription: "Whether the mailbox is suspended."},
					},
				},
			},
		},
	}
}

func (d *emailAccountsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *emailAccountsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data emailAccountsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	accounts, err := d.client.ListEmailAccounts(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("List email accounts failed", err.Error())
		return
	}

	elems := make([]attr.Value, 0, len(accounts))
	for _, a := range accounts {
		obj, diags := types.ObjectValue(emailAccountObjectType().AttrTypes, map[string]attr.Value{
			"username":  types.StringValue(a.Username),
			"email":     types.StringValue(a.Email),
			"quota":     types.Int64Value(a.Quota),
			"usage":     types.Float64Value(a.Usage),
			"limit":     types.Int64Value(a.Limit),
			"sent":      types.Int64Value(a.Sent),
			"suspended": types.BoolValue(a.Suspended),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elems = append(elems, obj)
	}

	list, diags := types.ListValue(emailAccountObjectType(), elems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Accounts = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
