package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackageResource(t *testing.T) {
	env := acctest.PreCheckReseller(t)

	name := tfacctest.RandomWithPrefix("tf-acc")

	create := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_reseller_package" "test" {
  name             = %q
  quota            = "5"
  domains          = "3"
  email_accounts   = "50"
  email_forwarders = "100"
  domain_pointers  = "unlimited"
}
`, name)

	update := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_reseller_package" "test" {
  name             = %q
  quota            = "10"
  domains          = "unlimited"
  email_accounts   = "75"
  email_forwarders = "100"
  domain_pointers  = "unlimited"
}
`, name)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: create,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "name", name),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "quota", "5"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domains", "3"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "email_accounts", "50"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domain_pointers", "unlimited"),
				),
			},
			{
				Config: update,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "quota", "10"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domains", "unlimited"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "email_accounts", "75"),
				),
			},
			{
				ResourceName:      "mxroute_reseller_package.test",
				ImportState:       true,
				ImportStateId:     name,
				ImportStateVerify: true,
			},
		},
	})
}
