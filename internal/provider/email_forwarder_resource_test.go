package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwarderResource(t *testing.T) {
	env := testAccPreCheck(t, true)

	alias := acctest.RandomWithPrefix("tf-acc")

	config := testAccDomainFixture(env, true) + fmt.Sprintf(`
resource "mxroute_email_forwarder" "test" {
  domain       = mxroute_domain.test.name
  alias        = %q
  destinations = ["forward-target@example.org"]
}
`, alias)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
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
