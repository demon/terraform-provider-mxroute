package domains

import (
	"context"
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*spamSettingsResource)(nil)
	_ resource.ResourceWithImportState = (*spamSettingsResource)(nil)
)

func NewSpamSettingsResource() resource.Resource {
	return &spamSettingsResource{}
}

type spamSettingsResource struct {
	client *client.Client
}

type spamSettingsModel struct {
	Domain    types.String `tfsdk:"domain"`
	HighScore types.Int64  `tfsdk:"high_score"`
}

func (r *spamSettingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_spam_settings"
}

func (r *spamSettingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the spam filter settings for a domain. Destroying this resource removes Terraform tracking but leaves the server-side `high_score` value unchanged, since the API has no delete endpoint.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain to manage spam settings for. Must already exist on the account.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"high_score": schema.Int64Attribute{
				MarkdownDescription: "Spam score threshold (1-50) above which messages are auto-deleted.",
				Required:            true,
				Validators: []validator.Int64{
					int64validator.Between(1, 50),
				},
			},
		},
	}
}

func (r *spamSettingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = c
}

func (r *spamSettingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spamSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics, "Create")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamSettingsResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spamSettingsModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	settings, err := r.client.GetSpamSettings(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read spam settings failed", err.Error())
		return
	}
	if settings == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.HighScore = types.Int64Value(settings.HighScore)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spamSettingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spamSettingsModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics, "Update")
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamSettingsResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *spamSettingsResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), req.ID)...)
}

func (r *spamSettingsResource) apply(ctx context.Context, plan *spamSettingsModel, diags *diag.Diagnostics, op string) {
	domain := plan.Domain.ValueString()
	if err := r.client.UpdateSpamSettings(ctx, domain, plan.HighScore.ValueInt64()); err != nil {
		diags.AddError(op+" spam settings failed", err.Error())
		return
	}

	settings, err := r.client.GetSpamSettings(ctx, domain)
	if err != nil {
		diags.AddError("Read after "+op+" failed", err.Error())
		return
	}
	if settings == nil {
		diags.AddError("Spam settings missing after "+op, domain)
		return
	}
	plan.HighScore = types.Int64Value(settings.HighScore)
}
