package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailAccountResource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")
	domain := os.Getenv("MXROUTE_TEST_DOMAIN")

	if server == "" || username == "" || apikey == "" || domain == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY, MXROUTE_TEST_DOMAIN to run")
	}

	mailbox := acctest.RandomWithPrefix("tf-acc")

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccEmailAccountConfig(server, username, apikey, domain, mailbox, "Init1Pass!", 1024, 500),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "username", mailbox),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "1024"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "500"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "email", mailbox+"@"+domain),
				),
			},
			{
				Config: testAccEmailAccountConfig(server, username, apikey, domain, mailbox, "Updat3dPass!", 2048, 1000),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_account.test", "quota", "2048"),
					resource.TestCheckResourceAttr("mxroute_email_account.test", "limit", "1000"),
				),
			},
			{
				ResourceName:                         "mxroute_email_account.test",
				ImportState:                          true,
				ImportStateId:                        domain + "/" + mailbox,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
				ImportStateVerifyIgnore:              []string{"password"},
			},
		},
	})
}

func testAccEmailAccountConfig(server, username, apikey, domain, mailbox, password string, quota, limit int) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %[1]q
  username = %[2]q
  apikey   = %[3]q
}

resource "mxroute_email_account" "test" {
  domain   = %[4]q
  username = %[5]q
  password = %[6]q
  quota    = %[7]d
  limit    = %[8]d
}
`, server, username, apikey, domain, mailbox, password, quota, limit)
}
