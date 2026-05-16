package reseller_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackagesDataSource(t *testing.T) {
	env := acctest.PreCheckReseller(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + `
data "mxroute_reseller_packages" "test" {}
`,
			Check: resource.TestCheckResourceAttrSet("data.mxroute_reseller_packages.test", "packages.#"),
		}},
	})
}
