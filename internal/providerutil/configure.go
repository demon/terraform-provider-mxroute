package providerutil

import (
	"fmt"

	"github.com/demon/terraform-provider-mxroute/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func ResourceClient(req resource.ConfigureRequest, resp *resource.ConfigureResponse) *client.Client {
	return clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func DataSourceClient(req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) *client.Client {
	return clientFromProviderData(req.ProviderData, &resp.Diagnostics)
}

func clientFromProviderData(providerData any, diags *diag.Diagnostics) *client.Client {
	if providerData == nil {
		return nil
	}
	c, ok := providerData.(*client.Client)
	if !ok {
		diags.AddError(
			"Unexpected provider data",
			fmt.Sprintf("got %T, want *client.Client. This is a provider bug; please report it.", providerData),
		)
		return nil
	}
	return c
}
