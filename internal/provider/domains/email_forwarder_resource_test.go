package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwarderResource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	alias := tfacctest.RandomWithPrefix("tf-acc")

	config := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_email_forwarder" "test" {
  domain       = %q
  alias        = %q
  destinations = ["forward-target@example.org"]
}
`, env.Domain, alias)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "alias", alias),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "destinations.#", "1"),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "email", alias+"@"+env.Domain),
				),
			},
			{
				ResourceName:                         "mxroute_email_forwarder.test",
				ImportState:                          true,
				ImportStateId:                        env.Domain + "/" + alias,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
			},
		},
	})
}
