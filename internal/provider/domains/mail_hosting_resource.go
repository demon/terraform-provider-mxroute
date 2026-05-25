package domains

import (
	"context"
	"errors"
	"net/http"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*mailHostingResource)(nil)
	_ resource.ResourceWithImportState = (*mailHostingResource)(nil)
)

func NewMailHostingResource() resource.Resource {
	return &mailHostingResource{}
}

type mailHostingResource struct {
	client *client.Client
}

type mailHostingModel struct {
	Domain  types.String `tfsdk:"domain"`
	Enabled types.Bool   `tfsdk:"enabled"`
}

func (r *mailHostingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_mail_hosting"
}

func (r *mailHostingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the mail hosting toggle for an MXRoute domain. Destroying this resource disables mail hosting for the domain; it does not remove the domain itself.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain to manage mail hosting for. Must already exist on the account.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"enabled": schema.BoolAttribute{
				MarkdownDescription: "Whether mail hosting is enabled for the domain.",
				Required:            true,
			},
		},
	}
}

func (r *mailHostingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *mailHostingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan mailHostingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := plan.Domain.ValueString()
	if err := r.client.SetMailHosting(ctx, domain, plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Set mail_hosting failed", err.Error())
		return
	}

	d, err := r.client.GetDomain(ctx, domain)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if d == nil {
		resp.Diagnostics.AddError("Domain missing after setting mail hosting", domain)
		return
	}

	plan.Enabled = types.BoolValue(d.MailHosting)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mailHostingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state mailHostingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	d, err := r.client.GetDomain(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read domain failed", err.Error())
		return
	}
	if d == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.Enabled = types.BoolValue(d.MailHosting)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *mailHostingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan mailHostingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := plan.Domain.ValueString()
	if err := r.client.SetMailHosting(ctx, domain, plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("Set mail_hosting failed", err.Error())
		return
	}

	d, err := r.client.GetDomain(ctx, domain)
	if err != nil {
		resp.Diagnostics.AddError("Read after update failed", err.Error())
		return
	}
	if d != nil {
		plan.Enabled = types.BoolValue(d.MailHosting)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *mailHostingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state mailHostingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.SetMailHosting(ctx, state.Domain.ValueString(), false); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Disable mail_hosting failed", err.Error())
	}
}

func (r *mailHostingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), req.ID)...)
}
