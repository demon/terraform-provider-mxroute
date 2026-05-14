package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointerResource(t *testing.T) {
	env := testAccPreCheck(t, true)

	pointer := acctest.RandomWithPrefix("tf-acc") + ".test"

	config := testAccDomainFixture(env, true) + fmt.Sprintf(`
resource "mxroute_domain_pointer" "test" {
  domain  = mxroute_domain.test.name
  pointer = %q
  alias   = true
}
`, pointer)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "pointer", pointer),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "alias", "true"),
				),
			},
			{
				ResourceName:                         "mxroute_domain_pointer.test",
				ImportState:                          true,
				ImportStateId:                        env.Domain + "/" + pointer,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "pointer",
			},
		},
	})
}
