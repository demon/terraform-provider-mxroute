package domains

import (
	"context"
	"fmt"
	"strings"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/setplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*emailForwarderResource)(nil)
	_ resource.ResourceWithImportState = (*emailForwarderResource)(nil)
)

func NewEmailForwarderResource() resource.Resource {
	return &emailForwarderResource{}
}

type emailForwarderResource struct {
	client *client.Client
}

type emailForwarderModel struct {
	Domain       types.String `tfsdk:"domain"`
	Alias        types.String `tfsdk:"alias"`
	Destinations types.Set    `tfsdk:"destinations"`
	Email        types.String `tfsdk:"email"`
}

func (r *emailForwarderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_email_forwarder"
}

func (r *emailForwarderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an email forwarder on an MXRoute-hosted domain. The API has no update endpoint, so changes to `destinations` force replacement. Special destinations: `:blackhole:` silently discards, `:fail:` rejects.",
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: "Domain the forwarder belongs to.",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.DomainName()},
			},
			"alias": schema.StringAttribute{
				MarkdownDescription: "Local part of the forwarder address (before the `@`).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
				Validators:          []validator.String{providerutil.LocalPart()},
			},
			"destinations": schema.SetAttribute{
				MarkdownDescription: "Set of destination email addresses (or `:blackhole:` / `:fail:`).",
				Required:            true,
				ElementType:         types.StringType,
				PlanModifiers:       []planmodifier.Set{setplanmodifier.RequiresReplace()},
				Validators:          []validator.Set{setvalidator.SizeAtLeast(1)},
			},
			"email": schema.StringAttribute{
				MarkdownDescription: "Full forwarder address (`alias@domain`). Server-computed.",
				Computed:            true,
			},
		},
	}
}

func (r *emailForwarderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func setFromStrings(in []string) (types.Set, error) {
	elems := make([]attr.Value, 0, len(in))
	for _, s := range in {
		elems = append(elems, types.StringValue(s))
	}
	v, diags := types.SetValue(types.StringType, elems)
	if diags.HasError() {
		return types.SetNull(types.StringType), fmt.Errorf("%v", diags)
	}
	return v, nil
}

func (r *emailForwarderResource) refresh(ctx context.Context, state *emailForwarderModel) (bool, error) {
	f, err := r.client.GetForwarder(ctx, state.Domain.ValueString(), state.Alias.ValueString())
	if err != nil {
		return false, err
	}
	if f == nil {
		return false, nil
	}
	dests, err := setFromStrings(f.Destinations)
	if err != nil {
		return false, err
	}
	state.Destinations = dests
	state.Email = types.StringValue(f.Email)
	return true, nil
}

func (r *emailForwarderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan emailForwarderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	var dests []string
	resp.Diagnostics.Append(plan.Destinations.ElementsAs(ctx, &dests, false)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.client.CreateForwarder(ctx, plan.Domain.ValueString(), plan.Alias.ValueString(), dests); err != nil {
		resp.Diagnostics.AddError("Create email forwarder failed", err.Error())
		return
	}

	found, err := r.refresh(ctx, &plan)
	if err != nil {
		resp.Diagnostics.AddError("Read after create failed", err.Error())
		return
	}
	if !found {
		resp.Diagnostics.AddError("Forwarder missing after create", fmt.Sprintf("%s@%s", plan.Alias.ValueString(), plan.Domain.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *emailForwarderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state emailForwarderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	found, err := r.refresh(ctx, &state)
	if err != nil {
		resp.Diagnostics.AddError("Read email forwarder failed", err.Error())
		return
	}
	if !found {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *emailForwarderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan emailForwarderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *emailForwarderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state emailForwarderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteForwarder(ctx, state.Domain.ValueString(), state.Alias.ValueString()); err != nil {
		resp.Diagnostics.AddError("Delete email forwarder failed", err.Error())
	}
}

func (r *emailForwarderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Expected format `domain/alias` (e.g. `example.com/info`).")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("alias"), parts[1])...)
}
