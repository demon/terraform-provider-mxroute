package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainDataSource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	config := acctest.ProviderBlock(env) + fmt.Sprintf(`
data "mxroute_domain" "test" {
  name = %q
}
`, env.Domain)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: config,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_domain.test", "name", env.Domain),
				resource.TestCheckResourceAttrSet("data.mxroute_domain.test", "mail_hosting"),
				resource.TestCheckResourceAttrSet("data.mxroute_domain.test", "ssl_enabled"),
				resource.TestCheckResourceAttrSet("data.mxroute_domain.test", "pointers.#"),
			),
		}},
	})
}
