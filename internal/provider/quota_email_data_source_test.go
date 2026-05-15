package provider

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuotaEmailDataSource(t *testing.T) {
	env := acctest.PreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + `
data "mxroute_quota_email" "test" {}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_quota_email.test", "username"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota_email.test", "accounts.#"),
			),
		}},
	})
}
