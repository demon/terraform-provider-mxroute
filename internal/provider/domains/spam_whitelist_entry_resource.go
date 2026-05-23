package domains

import (
	"context"
	"errors"
	"net/http"
	"slices"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/demon/terraform-provider-mxroute/internal/providerutil"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var (
	_ resource.Resource                = (*spamWhitelistEntryResource)(nil)
	_ resource.ResourceWithImportState = (*spamWhitelistEntryResource)(nil)
)

func NewSpamWhitelistEntryResource() resource.Resource {
	return &spamWhitelistEntryResource{}
}

type spamWhitelistEntryResource struct {
	client *client.Client
}

func (r *spamWhitelistEntryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_spam_whitelist_entry"
}

func (r *spamWhitelistEntryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = spamListEntrySchema("whitelist")
}

func (r *spamWhitelistEntryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = providerutil.ResourceClient(req, resp)
}

func (r *spamWhitelistEntryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spamListEntryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.AddSpamWhitelistEntry(ctx, plan.Domain.ValueString(), plan.Entry.ValueString()); err != nil {
		resp.Diagnostics.AddError("Add spam whitelist entry failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamWhitelistEntryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spamListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	entries, err := r.client.ListSpamWhitelist(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read spam whitelist failed", err.Error())
		return
	}
	if !slices.Contains(entries, state.Entry.ValueString()) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spamWhitelistEntryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spamListEntryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamWhitelistEntryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spamListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteSpamWhitelistEntry(ctx, state.Domain.ValueString(), state.Entry.ValueString()); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Delete spam whitelist entry failed", err.Error())
	}
}

func (r *spamWhitelistEntryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importSpamListEntry(ctx, req, resp)
}
