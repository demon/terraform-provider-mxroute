package reseller

import (
	"context"
	"regexp"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*resellerUserResource)(nil)
	_ resource.ResourceWithImportState = (*resellerUserResource)(nil)
)

func NewResellerUserResource() resource.Resource {
	return &resellerUserResource{}
}

type resellerUserResource struct {
	client *client.Client
}

type resellerUserModel struct {
	Username       types.String  `tfsdk:"username"`
	Email          types.String  `tfsdk:"email"`
	Password       types.String  `tfsdk:"password"`
	Package        types.String  `tfsdk:"package"`
	Suspended      types.Bool    `tfsdk:"suspended"`
	Domain         types.String  `tfsdk:"domain"`
	QuotaLimit     types.Int64   `tfsdk:"quota_limit"`
	QuotaUsed      types.Float64 `tfsdk:"quota_used"`
	QuotaUnlimited types.Bool    `tfsdk:"quota_unlimited"`
}

func (r *resellerUserResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_user"
}

func (r *resellerUserResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a user under the reseller account. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API.",
		Attributes: map[string]schema.Attribute{
			"username": schema.StringAttribute{
				MarkdownDescription: "DirectAdmin username. 1–10 chars, lowercase letters, numbers, and underscores.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[a-z0-9_]{1,10}$`),
						"must be 1–10 chars: lowercase letters, digits, and underscores only",
					),
				},
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Contact email address. Immutable after creation.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.Email()},
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Account password. Minimum 8 characters.",
				Required:            true,
				Sensitive:           true,
				Validators:          []validator.String{stringvalidator.LengthAtLeast(8)},
			},
			"package": schema.StringAttribute{
				MarkdownDescription: "Name of the package assigned to the user.",
				Required:            true,
			},
			"suspended": schema.BoolAttribute{
				MarkdownDescription: "Whether the user is suspended. Defaults to `false`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(false),
			},
			"domain": schema.StringAttribute{
				MarkdownDescription: "Primary domain attached to the user. Server-computed.",
				Computed:            true,
			},
			"quota_limit": schema.Int64Attribute{
				MarkdownDescription: "Quota limit in MB. `null` when the user has unlimited quota. Server-computed from the assigned package.",
				Computed:            true,
			},
			"quota_used": schema.Float64Attribute{
				MarkdownDescription: "Current quota usage in MB. Server-reported.",
				Computed:            true,
			},
			"quota_unlimited": schema.BoolAttribute{
				MarkdownDescription: "Whether the user has an unlimited quota. Server-computed from the assigned package.",
				Computed:            true,
			},
		},
	}
}

func (r *resellerUserResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *resellerUserResource) refresh(ctx context.Context, state *resellerUserModel) (bool, error) {
	user, err := r.client.GetResellerUser(ctx, state.Username.ValueString())
	if err != nil {
		return false, err
	}
	if user == nil {
		return false, nil
	}
	state.Email = types.StringValue(user.Email)
	state.Package = types.StringValue(user.Package)
	state.Suspended = types.BoolValue(user.Suspended)
	state.Domain = types.StringValue(user.Domain)
	state.QuotaLimit = quotaLimitInt(user.Quota.Limit)
	state.QuotaUsed = types.Float64Value(user.Quota.Used)
	state.QuotaUnlimited = types.BoolValue(user.Quota.Unlimited)
	return true, nil
}

func (r *resellerUserResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resellerUserModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateResellerUser(ctx, client.CreateResellerUserRequest{
		Username: plan.Username.ValueString(),
		Email:    plan.Email.ValueString(),
		Password: plan.Password.ValueString(),
		Package:  plan.Package.ValueString(),
	}); err != nil {
		resp.Diagnostics.AddError("Create reseller user failed", err.Error())
		return
	}

	if plan.Suspended.ValueBool() {
		if err := r.client.SuspendResellerUser(ctx, plan.Username.ValueString()); err != nil {
			resp.Diagnostics.AddError("Suspend reseller user failed", err.Error())
			return
		}
	}

	found, err := r.refresh(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Reseller user missing after create", plan.Username.ValueString())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resellerUserResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resellerUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.refresh(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError("Read reseller user failed", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resellerUserResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resellerUserModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	username := plan.Username.ValueString()

	if !plan.Password.Equal(state.Password) {
		v := plan.Password.ValueString()
		if err := r.client.UpdateResellerUser(ctx, username, client.UpdateResellerUserRequest{Password: &v}); err != nil {
			resp.Diagnostics.AddError("Update reseller user password failed", err.Error())
			return
		}
	}

	if !plan.Package.Equal(state.Package) {
		if err := r.client.ChangeResellerUserPackage(ctx, username, plan.Package.ValueString()); err != nil {
			resp.Diagnostics.AddError("Change reseller user package failed", err.Error())
			return
		}
	}

	if !plan.Suspended.Equal(state.Suspended) {
		var err error
		if plan.Suspended.ValueBool() {
			err = r.client.SuspendResellerUser(ctx, username)
		} else {
			err = r.client.UnsuspendResellerUser(ctx, username)
		}
		if err != nil {
			resp.Diagnostics.AddError("Toggle reseller user suspension failed", err.Error())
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

func (r *resellerUserResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resellerUserModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteResellerUser(ctx, state.Username.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete reseller user failed", err.Error())
	}
}

func (r *resellerUserResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("username"), req.ID)...)
}
