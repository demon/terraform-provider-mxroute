package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainResource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")
	domain := os.Getenv("MXROUTE_TEST_DOMAIN")

	if server == "" || username == "" || apikey == "" || domain == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY, MXROUTE_TEST_DOMAIN to run")
	}

	fqdn := fmt.Sprintf("tf-%s.%s", acctest.RandString(8), domain)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDomainConfig(server, username, apikey, fqdn, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "name", fqdn),
					resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "true"),
				),
			},
			{
				ResourceName:      "mxroute_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDomainConfig(server, username, apikey, fqdn, false),
				Check:  resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "false"),
			},
		},
	})
}

func testAccDomainConfig(server, username, apikey, domain string, mailHosting bool) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %[1]q
  username = %[2]q
  apikey   = %[3]q
}

resource "mxroute_domain" "test" {
  name         = %[4]q
  mail_hosting = %[5]t
}
`, server, username, apikey, domain, mailHosting)
}
