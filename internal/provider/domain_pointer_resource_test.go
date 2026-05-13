package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointerResource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")
	domain := os.Getenv("MXROUTE_TEST_DOMAIN")

	if server == "" || username == "" || apikey == "" || domain == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY, MXROUTE_TEST_DOMAIN to run")
	}

	pointer := acctest.RandomWithPrefix("tf-acc") + ".test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDomainPointerConfig(server, username, apikey, domain, pointer, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "pointer", pointer),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "alias", "true"),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "type", "alias"),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "target", domain),
				),
			},
			{
				ResourceName:      "mxroute_domain_pointer.test",
				ImportState:       true,
				ImportStateId:     domain + "/" + pointer,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccDomainPointerConfig(server, username, apikey, domain, pointer string, alias bool) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %[1]q
  username = %[2]q
  apikey   = %[3]q
}

resource "mxroute_domain_pointer" "test" {
  domain  = %[4]q
  pointer = %[5]q
  alias   = %[6]t
}
`, server, username, apikey, domain, pointer, alias)
}
