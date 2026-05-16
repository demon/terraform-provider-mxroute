package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerUserResource(t *testing.T) {
	env := acctest.PreCheckReseller(t)

	pkgA := tfacctest.RandomWithPrefix("tf-acc")
	pkgB := tfacctest.RandomWithPrefix("tf-acc")
	username := fmt.Sprintf("tfa%06d", tfacctest.RandIntRange(0, 999999))

	packages := fmt.Sprintf(`
resource "mxroute_reseller_package" "a" {
  name           = %q
  quota          = "1"
  email_accounts = "10"
}

resource "mxroute_reseller_package" "b" {
  name           = %q
  quota          = "2"
  email_accounts = "20"
}
`, pkgA, pkgB)

	create := acctest.ProviderBlock(env) + packages + fmt.Sprintf(`
resource "mxroute_reseller_user" "test" {
  username = %q
  email    = "%s@example.com"
  password = "InitialP4ss!"
  package  = mxroute_reseller_package.a.name
}
`, username, username)

	update := acctest.ProviderBlock(env) + packages + fmt.Sprintf(`
resource "mxroute_reseller_user" "test" {
  username  = %q
  email     = "%s@example.com"
  password  = "RotatedP4ss!"
  package   = mxroute_reseller_package.b.name
  suspended = true
}
`, username, username)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: create,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "username", username),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "email", username+"@example.com"),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "package", pkgA),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "suspended", "false"),
					resource.TestCheckResourceAttrSet("mxroute_reseller_user.test", "domain"),
				),
			},
			{
				Config: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "package", pkgB),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "suspended", "true"),
				),
			},
			{
				ResourceName:            "mxroute_reseller_user.test",
				ImportState:             true,
				ImportStateId:           username,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}
