package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackageDataSource(t *testing.T) {
	env := acctest.PreCheckReseller(t)

	name := tfacctest.RandomWithPrefix("tf-acc")

	config := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_reseller_package" "seed" {
  name           = %q
  quota          = "2"
  email_accounts = "25"
}

data "mxroute_reseller_package" "test" {
  name = mxroute_reseller_package.seed.name
}
`, name)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "name", name),
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "quota", "2"),
				resource.TestCheckResourceAttr("data.mxroute_reseller_package.test", "email_accounts", "25"),
			),
		}},
	})
}
