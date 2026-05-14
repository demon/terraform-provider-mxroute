package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainResource(t *testing.T) {
	env := acctest.PreCheckDomainResource(t)

	domainConfig := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_domain" "test" {
  name = %q
}
`, env.NewDomain)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: domainConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "name", env.NewDomain),
					resource.TestCheckResourceAttrSet("mxroute_domain.test", "ssl_enabled"),
				),
			},
			{
				ResourceName:      "mxroute_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
