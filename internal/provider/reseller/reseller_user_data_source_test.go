package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerUserDataSource(t *testing.T) {
	env := acctest.PreCheckReseller(t)

	pkg := tfacctest.RandomWithPrefix("tf-acc")
	username := fmt.Sprintf("tfa%06d", tfacctest.RandIntRange(0, 999999))

	config := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_reseller_package" "seed" {
  name           = %q
  quota          = "1"
  email_accounts = "10"
}

resource "mxroute_reseller_user" "seed" {
  username = %q
  email    = "%s@example.com"
  password = "InitialP4ss!"
  package  = mxroute_reseller_package.seed.name
}

data "mxroute_reseller_user" "test" {
  username = mxroute_reseller_user.seed.username
}
`, pkg, username, username)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "username", username),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "email", username+"@example.com"),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "package", pkg),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "suspended", "false"),
				resource.TestCheckResourceAttrSet("data.mxroute_reseller_user.test", "domain"),
			),
		}},
	})
}
