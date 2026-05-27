package domains

import (
	"context"
	"fmt"
	"strings"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*emailAccountResource)(nil)
	_ resource.ResourceWithImportState = (*emailAccountResource)(nil)
)

func NewEmailAccountResource() resource.Resource {
	return &emailAccountResource{}
}

type emailAccountResource struct {
	client *client.Client
}

type emailAccountModel struct {
	Domain    types.String  `tfsdk:"domain"`
	Username  types.String  `tfsdk:"username"`
	Password  types.String  `tfsdk:"password"`
	Quota     types.Int64   `tfsdk:"quota"`
	Limit     types.Int64   `tfsdk:"limit"`
	Email     types.String  `tfsdk:"email"`
	Usage     types.Float64 `tfsdk:"usage"`
	Sent      types.Int64   `tfsdk:"sent"`
	Suspended types.Bool    `tfsdk:"suspended"`
}

func (r *emailAccountResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_account"
}

func (r *emailAccountResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an email account (mailbox) on an MXroute-hosted domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain the mailbox belongs to.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Local part of the email address (before the `@`).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.LocalPart()},
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Mailbox password. Must be at least 8 characters and include uppercase, lowercase, and a digit.",
				Required:            true,
				Sensitive:           true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(8)},
			},
			"quota": schema.Int64Attribute{
				MarkdownDescription: "Storage quota in MB. `0` means unlimited. Defaults to `1024` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"limit": schema.Int64Attribute{
				MarkdownDescription: "Daily outbound send limit. Defaults to `9600` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.Int64{int64validator.AtLeast(0)},
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Full email address (`username@domain`). Server-computed.",
				Computed:            true,
			},
			"usage": schema.Float64Attribute{
				MarkdownDescription: "Current disk usage in MB. Server-reported.",
				Computed:            true,
			},
			"sent": schema.Int64Attribute{
				MarkdownDescription: "Emails sent today. Server-reported.",
				Computed:            true,
			},
			"suspended": schema.BoolAttribute{
				MarkdownDescription: "Whether the mailbox is suspended. Server-reported.",
				Computed:            true,
			},
		},
	}
}

func (r *emailAccountResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *emailAccountResource) refresh(ctx context.Context, state *emailAccountModel) (bool, error) {
	acct, err := r.client.GetEmailAccount(ctx, state.Domain.ValueString(), state.Username.ValueString())
	if err != nil {
		return false, err
	}
	if acct == nil {
		return false, nil
	}
	state.Quota = types.Int64Value(acct.Quota)
	state.Limit = types.Int64Value(acct.Limit)
	state.Email = types.StringValue(acct.Email)
	state.Usage = types.Float64Value(acct.Usage)
	state.Sent = types.Int64Value(acct.Sent)
	state.Suspended = types.BoolValue(acct.Suspended)
	return true, nil
}

func (r *emailAccountResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan emailAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := client.CreateEmailAccountRequest{
		Username: plan.Username.ValueString(),
		Password: plan.Password.ValueString(),
	}
	if !plan.Quota.IsNull() && !plan.Quota.IsUnknown() {
		v := plan.Quota.ValueInt64()
		body.Quota = &v
	}
	if !plan.Limit.IsNull() && !plan.Limit.IsUnknown() {
		v := plan.Limit.ValueInt64()
		body.Limit = &v
	}

	if err := r.client.CreateEmailAccount(ctx, plan.Domain.ValueString(), body); err != nil {
		resp.Diagnostics.AddError("Create email account failed", err.Error())
		return
	}

	found, err := r.refresh(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Email account missing after create", fmt.Sprintf("%s@%s", plan.Username.ValueString(), plan.Domain.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *emailAccountResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state emailAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.refresh(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError("Read email account failed", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *emailAccountResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state emailAccountModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var body client.UpdateEmailAccountRequest
	if !plan.Password.Equal(state.Password) {
		v := plan.Password.ValueString()
		body.Password = &v
	}
	if !plan.Quota.Equal(state.Quota) && !plan.Quota.IsNull() && !plan.Quota.IsUnknown() {
		v := plan.Quota.ValueInt64()
		body.Quota = &v
	}
	if !plan.Limit.Equal(state.Limit) && !plan.Limit.IsNull() && !plan.Limit.IsUnknown() {
		v := plan.Limit.ValueInt64()
		body.Limit = &v
	}

	if body.Password != nil || body.Quota != nil || body.Limit != nil {
		if err := r.client.UpdateEmailAccount(ctx, plan.Domain.ValueString(), plan.Username.ValueString(), body); err != nil {
			resp.Diagnostics.AddError("Update email account failed", err.Error())
			return
		}
	}

	found, err := r.refresh(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Read after update failed", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *emailAccountResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state emailAccountModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteEmailAccount(ctx, state.Domain.ValueString(), state.Username.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete email account failed", err.Error())
	}
}

func (r *emailAccountResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format `domain/username` (e.g. `example.com/info`).")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), parts[1])...)
}
