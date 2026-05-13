package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwarderResource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")
	domain := os.Getenv("MXROUTE_TEST_DOMAIN")

	if server == "" || username == "" || apikey == "" || domain == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY, MXROUTE_TEST_DOMAIN to run")
	}

	alias := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccEmailForwarderConfig(server, username, apikey, domain, alias),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "alias", alias),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "destinations.#", "1"),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "email", alias+"@"+domain),
				),
			},
			{
				ResourceName:                         "mxroute_email_forwarder.test",
				ImportState:                          true,
				ImportStateId:                        domain + "/" + alias,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
			},
		},
	})
}

func testAccEmailForwarderConfig(server, username, apikey, domain, alias string) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %[1]q
  username = %[2]q
  apikey   = %[3]q
}

resource "mxroute_email_forwarder" "test" {
  domain       = %[4]q
  alias        = %[5]q
  destinations = ["forward-target@example.org"]
}
`, server, username, apikey, domain, alias)
}
