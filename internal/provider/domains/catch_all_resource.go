package domains

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	catchAllTypeFail      = "fail"
	catchAllTypeBlackhole = "blackhole"
	catchAllTypeAddress   = "address"
)

var (
	_ resource.Resource                   = (*catchAllResource)(nil)
	_ resource.ResourceWithImportState    = (*catchAllResource)(nil)
	_ resource.ResourceWithValidateConfig = (*catchAllResource)(nil)
)

func NewCatchAllResource() resource.Resource {
	return &catchAllResource{}
}

type catchAllResource struct {
	client *client.Client
}

type catchAllModel struct {
	Domain      types.String `tfsdk:"domain"`
	Type        types.String `tfsdk:"type"`
	Address     types.String `tfsdk:"address"`
	Description types.String `tfsdk:"description"`
}

func (r *catchAllResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_catch_all"
}

func (r *catchAllResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the catch-all behaviour for mail sent to unknown addresses under a domain. Destroying this resource resets the domain to `fail`.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain to manage the catch-all setting for. Must already exist on the account.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Catch-all behaviour: `fail` rejects unknown recipients, `blackhole` silently discards them, `address` forwards them to `address`.",
				Required:            true,
				Validators: []validator.String{
					stringvalidator.OneOf(catchAllTypeFail, catchAllTypeBlackhole, catchAllTypeAddress),
				},
			},
			"address": schema.StringAttribute{
				MarkdownDescription: "Destination email when `type = \"address\"`. Required in that case; must be unset otherwise.",
				Optional:            true,
				Validators:          []validator.String{providerutil.Email()},
			},
			"description": schema.StringAttribute{
				MarkdownDescription: "Human-readable description of the current catch-all setting. Server-managed.",
				Computed:            true,
			},
		},
	}
}

func (r *catchAllResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *catchAllResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data catchAllModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if data.Type.IsUnknown() || data.Type.IsNull() {
		return
	}

	switch data.Type.ValueString() {
	case catchAllTypeAddress:
		if data.Address.IsNull() || (!data.Address.IsUnknown() && data.Address.ValueString() == "") {
			resp.Diagnostics.AddAttributeError(
				path.Root("address"),
				"Missing address",
				"`address` must be set when `type = \"address\"`.",
			)
		}
	case catchAllTypeFail, catchAllTypeBlackhole:
		if !data.Address.IsNull() && !data.Address.IsUnknown() && data.Address.ValueString() != "" {
			resp.Diagnostics.AddAttributeError(
				path.Root("address"),
				"Unexpected address",
				fmt.Sprintf("`address` must not be set when `type = %q`.", data.Type.ValueString()),
			)
		}
	}
}

func (r *catchAllResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan catchAllModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics, &resp.State, "Create")
}

func (r *catchAllResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state catchAllModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	ca, err := r.client.GetCatchAll(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read catch-all failed", err.Error())
		return
	}
	if ca == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	r.populate(&state, ca)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *catchAllResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan catchAllModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, &plan, &resp.Diagnostics, &resp.State, "Update")
}

func (r *catchAllResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state catchAllModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.SetCatchAll(ctx, state.Domain.ValueString(), catchAllTypeFail, ""); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Reset catch-all failed", err.Error())
	}
}

func (r *catchAllResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), req.ID)...)
}

func (r *catchAllResource) apply(ctx context.Context, plan *catchAllModel, diags *diag.Diagnostics, state *tfsdk.State, op string) {
	domain := plan.Domain.ValueString()
	if err := r.client.SetCatchAll(ctx, domain, plan.Type.ValueString(), plan.Address.ValueString()); err != nil {
		diags.AddError(op+" catch-all failed", err.Error())
		return
	}

	ca, err := r.client.GetCatchAll(ctx, domain)
	if err != nil {
		diags.AddError("Read after "+op+" failed", err.Error())
		return
	}
	if ca == nil {
		diags.AddError("Catch-all missing after "+op, domain)
		return
	}

	r.populate(plan, ca)
	diags.Append(state.Set(ctx, plan)...)
}

func (r *catchAllResource) populate(m *catchAllModel, ca *client.CatchAll) {
	m.Type = types.StringValue(ca.Type)
	if ca.Type == catchAllTypeAddress {
		m.Address = types.StringValue(ca.Address)
	} else {
		m.Address = types.StringNull()
	}
	m.Description = types.StringValue(ca.Description)
}
