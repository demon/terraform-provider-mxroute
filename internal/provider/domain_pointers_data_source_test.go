package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointersDataSource(t *testing.T) {
	env := testAccPreCheck(t, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccDomainFixture(env, true) + `
data "mxroute_domain_pointers" "test" {
  domain = mxroute_domain.test.name
}
`,
			Check: resource.TestCheckResourceAttrSet("data.mxroute_domain_pointers.test", "pointers.#"),
		}},
	})
}
