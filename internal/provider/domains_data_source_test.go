package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainsDataSource(t *testing.T) {
	env := testAccPreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccProviderBlock(env) + `
data "mxroute_domains" "test" {}
`,
			Check: resource.TestCheckResourceAttrSet("data.mxroute_domains.test", "domains.#"),
		}},
	})
}
