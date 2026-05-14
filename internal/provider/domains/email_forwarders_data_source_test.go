package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwardersDataSource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + fmt.Sprintf(`
data "mxroute_email_forwarders" "test" {
  domain = %q
}
`, env.Domain),
			Check: resource.TestCheckResourceAttrSet("data.mxroute_email_forwarders.test", "forwarders.#"),
		}},
	})
}
