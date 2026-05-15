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

var _ datasource.DataSource = (*quotaDataSource)(nil)

func NewQuotaDataSource() datasource.DataSource {
	return &quotaDataSource{}
}

type quotaDataSource struct {
	client *client.Client
}

type quotaModel struct {
	Username    types.String  `tfsdk:"username"`
	TotalUsed   types.Int64   `tfsdk:"total_used"`
	TotalLimit  types.Int64   `tfsdk:"total_limit"`
	PercentUsed types.Float64 `tfsdk:"percent_used"`
	Breakdown   types.Object  `tfsdk:"breakdown"`
	GracePeriod types.Object  `tfsdk:"grace_period"`
	UpdatedAt   types.String  `tfsdk:"updated_at"`
}

var quotaBreakdownAttrTypes = map[string]attr.Type{
	"email":     types.Int64Type,
	"web":       types.Int64Type,
	"databases": types.Int64Type,
	"backups":   types.Int64Type,
	"other":     types.Int64Type,
}

var quotaGracePeriodAttrTypes = map[string]attr.Type{
	"days_remaining": types.Int64Type,
	"deadline":       types.StringType,
}

func (d *quotaDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_quota"
}

func (d *quotaDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Returns overall account disk usage, quota limit, usage percentage, category breakdown, and grace period status. Refreshed hourly upstream.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "DirectAdmin username for the account.",
				Computed:            true,
			},
			"total_used": schema.Int64Attribute{
				MarkdownDescription: "Total bytes used across all categories.",
				Computed:            true,
			},
			"total_limit": schema.Int64Attribute{
				MarkdownDescription: "Quota limit in bytes. `0` means unlimited.",
				Computed:            true,
			},
			"percent_used": schema.Float64Attribute{
				MarkdownDescription: "Usage as a percentage of the quota limit.",
				Computed:            true,
			},
			"breakdown": schema.SingleNestedAttribute{
				MarkdownDescription: "Disk usage by category, in bytes.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"email":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Bytes used by email."},
					"web":       schema.Int64Attribute{Computed: true, MarkdownDescription: "Bytes used by web content."},
					"databases": schema.Int64Attribute{Computed: true, MarkdownDescription: "Bytes used by databases."},
					"backups":   schema.Int64Attribute{Computed: true, MarkdownDescription: "Bytes used by backups."},
					"other":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Bytes used by other content."},
				},
			},
			"grace_period": schema.SingleNestedAttribute{
				MarkdownDescription: "Present when the account has exceeded its quota; `null` otherwise.",
				Computed:            true,
				Attributes: map[string]schema.Attribute{
					"days_remaining": schema.Int64Attribute{Computed: true, MarkdownDescription: "Days remaining in the grace period."},
					"deadline":       schema.StringAttribute{Computed: true, MarkdownDescription: "ISO 8601 timestamp when the grace period ends."},
				},
			},
			"updated_at": schema.StringAttribute{
				MarkdownDescription: "ISO 8601 timestamp of the last upstream refresh.",
				Computed:            true,
			},
		},
	}
}

func (d *quotaDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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

func (d *quotaDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	q, err := d.client.GetQuota(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Read quota failed", err.Error())
		return
	}

	breakdown, diags := types.ObjectValue(quotaBreakdownAttrTypes, map[string]attr.Value{
		"email":     types.Int64Value(q.Breakdown.Email),
		"web":       types.Int64Value(q.Breakdown.Web),
		"databases": types.Int64Value(q.Breakdown.Databases),
		"backups":   types.Int64Value(q.Breakdown.Backups),
		"other":     types.Int64Value(q.Breakdown.Other),
	})
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	var grace types.Object
	if q.GracePeriod == nil {
		grace = types.ObjectNull(quotaGracePeriodAttrTypes)
	} else {
		grace, diags = types.ObjectValue(quotaGracePeriodAttrTypes, map[string]attr.Value{
			"days_remaining": types.Int64Value(q.GracePeriod.DaysRemaining),
			"deadline":       types.StringValue(q.GracePeriod.Deadline),
		})
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &quotaModel{
		Username:    types.StringValue(q.Username),
		TotalUsed:   types.Int64Value(q.TotalUsed),
		TotalLimit:  types.Int64Value(q.TotalLimit),
		PercentUsed: types.Float64Value(q.PercentUsed),
		Breakdown:   breakdown,
		GracePeriod: grace,
		UpdatedAt:   types.StringValue(q.UpdatedAt),
	})...)
}
