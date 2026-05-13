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

var _ datasource.DataSource = (*domainPointersDataSource)(nil)

func NewDomainPointersDataSource() datasource.DataSource {
	return &domainPointersDataSource{}
}

type domainPointersDataSource struct {
	client *client.Client
}

type domainPointersModel struct {
	Domain   types.String `tfsdk:"domain"`
	Pointers types.List   `tfsdk:"pointers"`
}

func (d *domainPointersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain_pointers"
}

func pointerObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"pointer": types.StringType,
			"type":    types.StringType,
			"target":  types.StringType,
		},
	}
}

func (d *domainPointersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all pointers (aliases and redirects) configured for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Target domain whose pointers should be listed.",
				Required:            true,
			},
			"pointers": schema.ListNestedAttribute{
				MarkdownDescription: "Pointers configured for the domain.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"pointer": schema.StringAttribute{
							MarkdownDescription: "Pointer domain.",
							Computed:            true,
						},
						"type": schema.StringAttribute{
							MarkdownDescription: "Pointer type: `alias` or `redirect`.",
							Computed:            true,
						},
						"target": schema.StringAttribute{
							MarkdownDescription: "Target domain.",
							Computed:            true,
						},
					},
				},
			},
		},
	}
}

func (d *domainPointersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *domainPointersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data domainPointersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	pointers, err := d.client.ListDomainPointers(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("List domain pointers failed", err.Error())
		return
	}

	elems := make([]attr.Value, 0, len(pointers))
	for _, p := range pointers {
		obj, diags := types.ObjectValue(pointerObjectType().AttrTypes, map[string]attr.Value{
			"pointer": types.StringValue(p.Pointer),
			"type":    types.StringValue(p.Type),
			"target":  types.StringValue(p.Target),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elems = append(elems, obj)
	}

	list, diags := types.ListValue(pointerObjectType(), elems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Pointers = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
