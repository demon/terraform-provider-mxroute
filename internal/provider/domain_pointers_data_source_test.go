package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointersDataSource(t *testing.T) {
	env := testAccPreCheck(t, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccProviderBlock(env) + fmt.Sprintf(`
data "mxroute_domain_pointers" "test" {
  domain = %q
}
`, env.Domain),
			Check: resource.TestCheckResourceAttrSet("data.mxroute_domain_pointers.test", "pointers.#"),
		}},
	})
}
