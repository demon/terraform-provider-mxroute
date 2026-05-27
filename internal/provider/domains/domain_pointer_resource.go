package domains

import (
	"context"
	"fmt"
	"strings"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*domainPointerResource)(nil)
	_ resource.ResourceWithImportState = (*domainPointerResource)(nil)
)

func NewDomainPointerResource() resource.Resource {
	return &domainPointerResource{}
}

type domainPointerResource struct {
	client *client.Client
}

type domainPointerModel struct {
	Domain  types.String `tfsdk:"domain"`
	Pointer types.String `tfsdk:"pointer"`
	Alias   types.Bool   `tfsdk:"alias"`
}

func (r *domainPointerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain_pointer"
}

func (r *domainPointerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a domain pointer (alias or redirect) targeting an MXroute-hosted domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Target domain that the pointer resolves to (must exist on the account).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"pointer": schema.StringAttribute{
				MarkdownDescription: "Pointer domain that aliases or redirects to `domain`.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"alias": schema.BoolAttribute{
				MarkdownDescription: "If `true`, the pointer is an alias (mail accepted under the pointer name). If `false`, it is a redirect. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *domainPointerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *domainPointerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan domainPointerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	domain := plan.Domain.ValueString()
	pointer := plan.Pointer.ValueString()
	alias := plan.Alias.ValueBool()

	if err := r.client.CreateDomainPointer(ctx, domain, pointer, alias); err != nil {
		resp.Diagnostics.AddError("Create domain pointer failed", err.Error())
		return
	}

	p, err := r.client.GetDomainPointer(ctx, domain, pointer)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if p == nil {
		resp.Diagnostics.AddError("Pointer missing after create", fmt.Sprintf("%s -> %s", pointer, domain))
		return
	}

	plan.Alias = types.BoolValue(p.Type == "alias")
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainPointerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state domainPointerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}

	p, err := r.client.GetDomainPointer(ctx, state.Domain.ValueString(), state.Pointer.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read domain pointer failed", err.Error())
		return
	}
	if p == nil {
		resp.State.RemoveResource(ctx)
		return
	}

	state.Alias = types.BoolValue(p.Type == "alias")
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *domainPointerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan domainPointerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *domainPointerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state domainPointerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteDomainPointer(ctx, state.Domain.ValueString(), state.Pointer.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete domain pointer failed", err.Error())
	}
}

func (r *domainPointerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format `domain/pointer` (e.g. `example.com/alias.com`).")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("pointer"), parts[1])...)
}
