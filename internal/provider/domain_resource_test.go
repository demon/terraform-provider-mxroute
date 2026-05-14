package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainResource(t *testing.T) {
	env := testAccPreCheck(t, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDomainFixture(env, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "name", env.Domain),
					resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "true"),
				),
			},
			{
				ResourceName:      "mxroute_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDomainFixture(env, false),
				Check:  resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "false"),
			},
		},
	})
}
