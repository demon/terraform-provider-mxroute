package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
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
	Type    types.String `tfsdk:"type"`
	Target  types.String `tfsdk:"target"`
}

func (r *domainPointerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_domain_pointer"
}

func (r *domainPointerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a domain pointer (alias or redirect) targeting an MXRoute-hosted domain.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Target domain that the pointer resolves to (must exist on the account).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"pointer": schema.StringAttribute{
				MarkdownDescription: "Pointer domain that aliases or redirects to `domain`.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"alias": schema.BoolAttribute{
				MarkdownDescription: "If `true`, the pointer is an alias (mail accepted under the pointer name). If `false`, it is a redirect. Defaults to `true`.",
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				PlanModifiers:       []planmodifier.Bool{boolplanmodifier.RequiresReplace()},
			},
			"type": schema.StringAttribute{
				MarkdownDescription: "Server-reported pointer type: `alias` or `redirect`.",
				Computed:            true,
			},
			"target": schema.StringAttribute{
				MarkdownDescription: "Server-reported target domain.",
				Computed:            true,
			},
		},
	}
}

func (r *domainPointerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

	plan.Type = types.StringValue(p.Type)
	plan.Target = types.StringValue(p.Target)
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

	state.Type = types.StringValue(p.Type)
	state.Target = types.StringValue(p.Target)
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
