package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCatchAllResource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	failConfig := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_catch_all" "test" {
  domain = %q
  type   = "fail"
}
`, env.Domain)

	addressConfig := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_catch_all" "test" {
  domain  = %q
  type    = "address"
  address = "catchall@example.org"
}
`, env.Domain)

	blackholeConfig := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_catch_all" "test" {
  domain = %q
  type   = "blackhole"
}
`, env.Domain)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: failConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "fail"),
					resource.TestCheckResourceAttrSet("mxroute_catch_all.test", "description"),
				),
			},
			{
				Config: addressConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "address"),
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "address", "catchall@example.org"),
				),
			},
			{
				ResourceName:      "mxroute_catch_all.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: blackholeConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "blackhole"),
					resource.TestCheckNoResourceAttr("mxroute_catch_all.test", "address"),
				),
			},
		},
	})
}
