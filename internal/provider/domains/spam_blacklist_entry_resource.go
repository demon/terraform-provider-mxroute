package domains

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*spamBlacklistEntryResource)(nil)
	_ resource.ResourceWithImportState = (*spamBlacklistEntryResource)(nil)
)

func NewSpamBlacklistEntryResource() resource.Resource {
	return &spamBlacklistEntryResource{}
}

type spamBlacklistEntryResource struct {
	client *client.Client
}

type spamListEntryModel struct {
	Domain types.String `tfsdk:"domain"`
	Entry  types.String `tfsdk:"entry"`
}

func (r *spamBlacklistEntryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_spam_blacklist_entry"
}

func (r *spamBlacklistEntryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = spamListEntrySchema("blacklist")
}

func (r *spamBlacklistEntryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureSpamClient(req, resp)
}

func (r *spamBlacklistEntryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan spamListEntryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.AddSpamBlacklistEntry(ctx, plan.Domain.ValueString(), plan.Entry.ValueString()); err != nil {
		resp.Diagnostics.AddError("Add spam blacklist entry failed", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamBlacklistEntryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state spamListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	entries, err := r.client.ListSpamBlacklist(ctx, state.Domain.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Read spam blacklist failed", err.Error())
		return
	}
	if !containsString(entries, state.Entry.ValueString()) {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *spamBlacklistEntryResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan spamListEntryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *spamBlacklistEntryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state spamListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.DeleteSpamBlacklistEntry(ctx, state.Domain.ValueString(), state.Entry.ValueString()); err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatus == http.StatusNotFound {
			return
		}
		resp.Diagnostics.AddError("Delete spam blacklist entry failed", err.Error())
	}
}

func (r *spamBlacklistEntryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importSpamListEntry(ctx, req, resp)
}

func spamListEntrySchema(list string) schema.Schema {
	return schema.Schema{
		MarkdownDescription: fmt.Sprintf("Manages a single entry in the spam %s for a domain.", list),
		Attributes: map[string]schema.Attribute{
			"domain": schema.StringAttribute{
				MarkdownDescription: fmt.Sprintf("Domain whose %s the entry belongs to. Must already exist on the account.", list),
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"entry": schema.StringAttribute{
				MarkdownDescription: "Email address or wildcard pattern (e.g. `*@example.com`).",
				Required:            true,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func configureSpamClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *client.Client {
	if req.ProviderData == nil {
		return nil
	}
	c, ok := req.ProviderData.(*client.Client)
	if !ok {
		resp.Diagnostics.AddError("Unexpected provider data", fmt.Sprintf("got %T", req.ProviderData))
		return nil
	}
	return c
}

func importSpamListEntry(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	domain, entry, ok := strings.Cut(req.ID, "/")
	if !ok || domain == "" || entry == "" {
		resp.Diagnostics.AddError(
			"Invalid import ID",
			"Expected `domain/entry`, e.g. `example.com/*@spammer.test`.",
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("domain"), domain)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("entry"), entry)...)
}

func containsString(haystack []string, needle string) bool {
	for _, s := range haystack {
		if s == needle {
			return true
		}
	}
	return false
}
