package provider

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuotaDataSource(t *testing.T) {
	t.Skip("Upstream /quota endpoint is currently returning 500 — re-enable when fixed.")
	env := acctest.PreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + `
data "mxroute_quota" "test" {}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "username"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "total_limit"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "updated_at"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "breakdown.email"),
			),
		}},
	})
}
