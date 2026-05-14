package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainResource(t *testing.T) {
	env := testAccPreCheckDomainResource(t)
	newDomain := os.Getenv("MXROUTE_NEW_TEST_DOMAIN")

	if newDomain == "" {
		t.Skip("MXROUTE_NEW_TEST_DOMAIN must be set")
	}

	domainConfig := func(mailHosting bool) string {
		return testAccProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_domain" "test" {
  name         = %q
  mail_hosting = %t
}
`, newDomain, mailHosting)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: domainConfig(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "name", newDomain),
					resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "true"),
				),
			},
			{
				ResourceName:      "mxroute_domain.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: domainConfig(false),
				Check:  resource.TestCheckResourceAttr("mxroute_domain.test", "mail_hosting", "false"),
			},
		},
	})
}
