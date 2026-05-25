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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*resellerPackageResource)(nil)
	_ resource.ResourceWithImportState = (*resellerPackageResource)(nil)
)

func NewResellerPackageResource() resource.Resource {
	return &resellerPackageResource{}
}

type resellerPackageResource struct {
	client *client.Client
}

type resellerPackageModel struct {
	Name            types.String `tfsdk:"name"`
	Quota           types.String `tfsdk:"quota"`
	Domains         types.String `tfsdk:"domains"`
	EmailAccounts   types.String `tfsdk:"email_accounts"`
	EmailForwarders types.String `tfsdk:"email_forwarders"`
	DomainPointers  types.String `tfsdk:"domain_pointers"`
}

func (r *resellerPackageResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_reseller_package"
}

func (r *resellerPackageResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a reseller account package. Requires a reseller-enabled MXRoute account; non-reseller accounts will receive a `FORBIDDEN` error from the API. Each setting accepts either a numeric string or the literal `\"unlimited\"`.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				MarkdownDescription: "Package name. Letters, numbers, underscores, and hyphens.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators: []validator.String{
					stringvalidator.RegexMatches(
						regexp.MustCompile(`^[A-Za-z0-9_-]+$`),
						"must contain only letters, digits, `_`, and `-`",
					),
				},
			},
			"quota": schema.StringAttribute{
				MarkdownDescription: "Mailbox disk quota in GB, or `unlimited`. Defaults to `\"1\"` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{providerutil.NumericOrUnlimited()},
			},
			"domains": schema.StringAttribute{
				MarkdownDescription: "Maximum number of domains, or `unlimited`. Defaults to `\"1\"` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{providerutil.NumericOrUnlimited()},
			},
			"email_accounts": schema.StringAttribute{
				MarkdownDescription: "Maximum number of email accounts, or `unlimited`. Defaults to `\"100\"` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{providerutil.NumericOrUnlimited()},
			},
			"email_forwarders": schema.StringAttribute{
				MarkdownDescription: "Maximum number of email forwarders, or `unlimited`. Defaults to `\"100\"` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{providerutil.NumericOrUnlimited()},
			},
			"domain_pointers": schema.StringAttribute{
				MarkdownDescription: "Maximum number of domain pointers, or `unlimited`. Defaults to `\"10\"` server-side when omitted.",
				Optional:            true,
				Computed:            true,
				Validators:          []validator.String{providerutil.NumericOrUnlimited()},
			},
		},
	}
}

func (r *resellerPackageResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *resellerPackageResource) refresh(ctx context.Context, state *resellerPackageModel) (bool, error) {
	pkg, err := r.client.GetResellerPackage(ctx, state.Name.ValueString())
	if err != nil {
		return false, err
	}
	if pkg == nil {
		return false, nil
	}
	state.Quota, state.Domains, state.EmailAccounts, state.EmailForwarders, state.DomainPointers = settingsToStrings(pkg.Settings)
	return true, nil
}

func optionalStringPtr(v types.String) *string {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	s := v.ValueString()
	return &s
}

func (r *resellerPackageResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan resellerPackageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	body := client.CreateResellerPackageRequest{
		Name:            plan.Name.ValueString(),
		Quota:           optionalStringPtr(plan.Quota),
		Domains:         optionalStringPtr(plan.Domains),
		EmailAccounts:   optionalStringPtr(plan.EmailAccounts),
		EmailForwarders: optionalStringPtr(plan.EmailForwarders),
		DomainPointers:  optionalStringPtr(plan.DomainPointers),
	}

	if err := r.client.CreateResellerPackage(ctx, body); err != nil {
		resp.Diagnostics.AddError("Create reseller package failed", err.Error())
		return
	}

	found, err := r.refresh(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Reseller package missing after create", plan.Name.ValueString())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *resellerPackageResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state resellerPackageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	found, err := r.refresh(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError("Read reseller package failed", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *resellerPackageResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state resellerPackageModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var body client.UpdateResellerPackageRequest
	changed := false
	if !plan.Quota.Equal(state.Quota) && !plan.Quota.IsNull() && !plan.Quota.IsUnknown() {
		v := plan.Quota.ValueString()
		body.Quota = &v
		changed = true
	}
	if !plan.Domains.Equal(state.Domains) && !plan.Domains.IsNull() && !plan.Domains.IsUnknown() {
		v := plan.Domains.ValueString()
		body.Domains = &v
		changed = true
	}
	if !plan.EmailAccounts.Equal(state.EmailAccounts) && !plan.EmailAccounts.IsNull() && !plan.EmailAccounts.IsUnknown() {
		v := plan.EmailAccounts.ValueString()
		body.EmailAccounts = &v
		changed = true
	}
	if !plan.EmailForwarders.Equal(state.EmailForwarders) && !plan.EmailForwarders.IsNull() && !plan.EmailForwarders.IsUnknown() {
		v := plan.EmailForwarders.ValueString()
		body.EmailForwarders = &v
		changed = true
	}
	if !plan.DomainPointers.Equal(state.DomainPointers) && !plan.DomainPointers.IsNull() && !plan.DomainPointers.IsUnknown() {
		v := plan.DomainPointers.ValueString()
		body.DomainPointers = &v
		changed = true
	}

	if changed {
		if err := r.client.UpdateResellerPackage(ctx, plan.Name.ValueString(), body); err != nil {
			resp.Diagnostics.AddError("Update reseller package failed", err.Error())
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

func (r *resellerPackageResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state resellerPackageModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteResellerPackage(ctx, state.Name.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete reseller package failed", err.Error())
	}
}

func (r *resellerPackageResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
}
