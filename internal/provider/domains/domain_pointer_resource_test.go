package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointerResource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	pointer := tfacctest.RandomWithPrefix("tf-acc") + ".test"

	config := acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_domain_pointer" "test" {
  domain  = %q
  pointer = %q
  alias   = true
}
`, env.Domain, pointer)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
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
