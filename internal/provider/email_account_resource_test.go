package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailAccountResource(t *testing.T) {
	env := testAccPreCheck(t, true)

	mailbox := acctest.RandomWithPrefix("tf-acc")

	emailAccountConfig := func(password string, quota, limit int) string {
		return testAccDomainFixture(env, true) + fmt.Sprintf(`
resource "mxroute_email_account" "test" {
  domain   = mxroute_domain.test.name
  username = %q
  password = %q
  quota    = %d
  limit    = %d
}
`, mailbox, password, quota, limit)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: emailAccountConfig("Init1Pass!", 1024, 500),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "username", mailbox),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "1024"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "500"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "email", mailbox+"@"+env.Domain),
				),
			},
			{
				Config: emailAccountConfig("Updat3dPass!", 2048, 1000),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "2048"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "1000"),
				),
			},
			{
				ResourceName:                         "mxroute_email_account.test",
				ImportState:                          true,
				ImportStateId:                        env.Domain + "/" + mailbox,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
				ImportStateVerifyIgnore:              []string{"password"},
			},
		},
	})
}
