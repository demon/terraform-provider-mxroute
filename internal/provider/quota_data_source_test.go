package provider

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccQuotaDataSource(t *testing.T) {
	t.Skip("Upstream /quota endpoint is currently returning 500 — re-enable when fixed.")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile(`testdata/datasources/mxroute_quota.tf`),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "username"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "total_limit"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "updated_at"),
				resource.TestCheckResourceAttrSet("data.mxroute_quota.test", "breakdown.email"),
			),
		}},
	})
}
