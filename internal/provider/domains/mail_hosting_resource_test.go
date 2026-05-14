package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMailHostingResource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	cfg := func(enabled bool) string {
		return acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_mail_hosting" "test" {
  domain  = %q
  enabled = %t
}
`, env.Domain, enabled)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: cfg(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "enabled", "true"),
				),
			},
			{
				ResourceName:      "mxroute_mail_hosting.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: cfg(false),
				Check:  resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "enabled", "false"),
			},
		},
	})
}
