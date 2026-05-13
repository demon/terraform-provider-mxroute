package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointersDataSource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")
	domain := os.Getenv("MXROUTE_TEST_DOMAIN")

	if server == "" || username == "" || apikey == "" || domain == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY, MXROUTE_TEST_DOMAIN to run")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
provider "mxroute" {
  server   = %q
  username = %q
  apikey   = %q
}

data "mxroute_domain_pointers" "test" {
  domain = %q
}
`, server, username, apikey, domain),
			Check: resource.TestCheckResourceAttrSet("data.mxroute_domain_pointers.test", "pointers.#"),
		}},
	})
}
