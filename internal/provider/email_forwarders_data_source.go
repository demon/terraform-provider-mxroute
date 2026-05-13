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

var _ datasource.DataSource = (*emailForwardersDataSource)(nil)

func NewEmailForwardersDataSource() datasource.DataSource {
	return &emailForwardersDataSource{}
}

type emailForwardersDataSource struct {
	client *client.Client
}

type emailForwardersModel struct {
	Domain     types.String `tfsdk:"domain"`
	Forwarders types.List   `tfsdk:"forwarders"`
}

func (d *emailForwardersDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_forwarders"
}

func forwarderObjectType() types.ObjectType {
	return types.ObjectType{
		AttrTypes: map[string]attr.Type{
			"alias":        types.StringType,
			"email":        types.StringType,
			"destinations": types.SetType{ElemType: types.StringType},
		},
	}
}

func (d *emailForwardersDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Lists all email forwarders configured for a domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain whose forwarders should be listed.",
				Required:            true,
			},
			"forwarders": schema.ListNestedAttribute{
				MarkdownDescription: "Forwarders configured for the domain.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"alias": schema.StringAttribute{Computed: true, MarkdownDescription: "Local part of the forwarder."},
						"email": schema.StringAttribute{Computed: true, MarkdownDescription: "Full forwarder address."},
						"destinations": schema.SetAttribute{
							Computed:            true,
							ElementType:         types.StringType,
							MarkdownDescription: "Destination email addresses.",
						},
					},
				},
			},
		},
	}
}

func (d *emailForwardersDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *emailForwardersDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data emailForwardersModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	forwarders, err := d.client.ListForwarders(ctx, data.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("List email forwarders failed", err.Error())
		return
	}

	elems := make([]attr.Value, 0, len(forwarders))
	for _, f := range forwarders {
		dests, derr := setFromStrings(f.Destinations)
		if derr != nil {
			resp.Diagnostics.AddError("Build destinations failed", derr.Error())
			return
		}
		obj, diags := types.ObjectValue(forwarderObjectType().AttrTypes, map[string]attr.Value{
			"alias":        types.StringValue(f.Alias),
			"email":        types.StringValue(f.Email),
			"destinations": dests,
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		elems = append(elems, obj)
	}

	list, diags := types.ListValue(forwarderObjectType(), elems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Forwarders = list
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}
