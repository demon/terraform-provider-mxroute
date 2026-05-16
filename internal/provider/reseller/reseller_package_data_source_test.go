package reseller_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackageDataSource(t *testing.T) {
	_ = acctest.PreCheckReseller(t)

	name := tfacctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile("testdata/datasources/mxroute_reseller_package.tf"),
			ConfigVariables: config.Variables{
				"name": config.StringVariable(name),
			},
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "name", name),
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "quota", "2"),
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "email_accounts", "25"),
			),
		}},
	})
}
