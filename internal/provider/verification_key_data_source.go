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

var _ datasource.DataSource = (*verificationKeyDataSource)(nil)

func NewVerificationKeyDataSource() datasource.DataSource {
	return &verificationKeyDataSource{}
}

type verificationKeyDataSource struct {
	client *client.Client
}

type verificationKeyModel struct {
	Key         types.String `tfsdk:"key"`
	Record      types.Object `tfsdk:"record"`
	Description types.String `tfsdk:"description"`
}

var verificationKeyRecordTypes = map[string]attr.Type{
	"type":  types.StringType,
	"name":  types.StringType,
	"value": types.StringType,
}

func (d *verificationKeyDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_verification_key"
}

func (d *verificationKeyDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Returns the domain verification key. Add the TXT record below to a domain before calling `POST /domains`.",
		Attributes: map[string]schema.Attribute{
			"key": schema.StringAttribute{
				MarkdownDescription: "Verification key (e.g. `_da-verify-{hex}`).",
				Computed:            true,
			},
			"record": schema.SingleNestedAttribute{
				MarkdownDescription: "DNS TXT record to add at the registrar.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"type":  schema.StringAttribute{Computed: true},
					"name":  schema.StringAttribute{Computed: true},
					"value": schema.StringAttribute{Computed: true},
				},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Human-readable usage notes.",
				Computed:            true,
			},
		},
	}
}

func (d *verificationKeyDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *verificationKeyDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	vk, err := d.client.GetVerificationKey(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read verification key failed", err.Error())
		return
	}

	record, diags := types.ObjectValue(verificationKeyRecordTypes, map[string]attr.Value{
		"type":  types.StringValue(vk.Record.Type),
		"name":  types.StringValue(vk.Record.Name),
		"value": types.StringValue(vk.Record.Value),
	})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &verificationKeyModel{
		Key:         types.StringValue(vk.Key),
		Record:      record,
		Description: types.StringValue(vk.Description),
	})...)
}
