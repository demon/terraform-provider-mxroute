package provider

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = (*dnsDataSource)(nil)

func NewDNSDataSource() datasource.DataSource {
	return &dnsDataSource{}
}

type dnsDataSource struct {
	client *client.Client
}

type dnsModel struct {
	Domain       types.String `tfsdk:"domain"`
	MXRecords    types.List   `tfsdk:"mx_records"`
	SPF          types.Object `tfsdk:"spf"`
	DKIM         types.Object `tfsdk:"dkim"`
	Verification types.Object `tfsdk:"verification"`
}

var dnsMXRecordTypes = map[string]attr.Type{
	"priority":    types.Int64Type,
	"hostname":    types.StringType,
	"description": types.StringType,
}

var dnsRecordTypes = map[string]attr.Type{
	"type":  types.StringType,
	"name":  types.StringType,
	"value": types.StringType,
}

var dnsVerificationTypes = map[string]attr.Type{
	"type":        types.StringType,
	"name":        types.StringType,
	"value":       types.StringType,
	"description": types.StringType,
}

func (d *dnsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dns"
}

func (d *dnsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Returns the DNS records required to configure mail for a domain at its registrar (`GET /domains/{domain}/dns`).",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain to retrieve DNS configuration for.",
				Required:            true,
			},
			"mx_records": schema.ListNestedAttribute{
				MarkdownDescription: "MX records, ordered by priority.",
				Computed:            true,
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"priority":    schema.Int64Attribute{Computed: true},
						"hostname":    schema.StringAttribute{Computed: true},
						"description": schema.StringAttribute{Computed: true},
					},
				},
			},
			"spf": schema.SingleNestedAttribute{
				MarkdownDescription: "SPF TXT record.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"type":  schema.StringAttribute{Computed: true},
					"name":  schema.StringAttribute{Computed: true},
					"value": schema.StringAttribute{Computed: true},
				},
			},
			"dkim": schema.SingleNestedAttribute{
				MarkdownDescription: "DKIM TXT record. Null if DKIM is not configured for the domain.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"type":  schema.StringAttribute{Computed: true},
					"name":  schema.StringAttribute{Computed: true},
					"value": schema.StringAttribute{Computed: true},
				},
			},
			"verification": schema.SingleNestedAttribute{
				MarkdownDescription: "Domain ownership verification TXT record. Null once verification is complete.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"type":        schema.StringAttribute{Computed: true},
					"name":        schema.StringAttribute{Computed: true},
					"value":       schema.StringAttribute{Computed: true},
					"description": schema.StringAttribute{Computed: true},
				},
			},
		},
	}
}

func (d *dnsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *dnsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data dnsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := data.Domain.ValueString()
	info, err := d.client.GetDNS(ctx, domain)
	if err != nil {
		resp.Diagnostics.AddError("Read DNS configuration failed", err.Error())
		return
	}
	if info == nil {
		resp.Diagnostics.AddError("Domain not found", fmt.Sprintf("no DNS configuration returned for %q", domain))
		return
	}

	mxItems := make([]attr.Value, 0, len(info.MXRecords))
	for _, r := range info.MXRecords {
		obj, diags := types.ObjectValue(dnsMXRecordTypes, map[string]attr.Value{
			"priority":    types.Int64Value(int64(r.Priority)),
			"hostname":    types.StringValue(r.Hostname),
			"description": types.StringValue(r.Description),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
		mxItems = append(mxItems, obj)
	}
	mxList, diags := types.ListValue(types.ObjectType{AttrTypes: dnsMXRecordTypes}, mxItems)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	data.MXRecords = mxList

	data.SPF = recordToObject(info.SPF, dnsRecordTypes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	data.DKIM = recordToObject(info.DKIM, dnsRecordTypes, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	data.Verification = verificationToObject(info.Verification, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func recordToObject(r *client.DNSRecord, attrTypes map[string]attr.Type, diags *diag.Diagnostics) types.Object {
	if r == nil {
		return types.ObjectNull(attrTypes)
	}
	obj, d := types.ObjectValue(attrTypes, map[string]attr.Value{
		"type":  types.StringValue(r.Type),
		"name":  types.StringValue(r.Name),
		"value": types.StringValue(r.Value),
	})
	diags.Append(d...)
	return obj
}

func verificationToObject(r *client.DNSRecord, diags *diag.Diagnostics) types.Object {
	if r == nil {
		return types.ObjectNull(dnsVerificationTypes)
	}
	obj, d := types.ObjectValue(dnsVerificationTypes, map[string]attr.Value{
		"type":        types.StringValue(r.Type),
		"name":        types.StringValue(r.Name),
		"value":       types.StringValue(r.Value),
		"description": types.StringValue(r.Description),
	})
	diags.Append(d...)
	return obj
}
