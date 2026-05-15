package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpamWhitelistEntryResource(t *testing.T) {
	env := acctest.PreCheck(t, true)
	entry := "tf-acc-whitelist@trusted.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_spam_whitelist_entry" "test" {
  domain = %q
  entry  = %q
}
`, env.Domain, entry),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_whitelist_entry.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_spam_whitelist_entry.test", "entry", entry),
				),
			},
			{
				ResourceName:      "mxroute_spam_whitelist_entry.test",
				ImportState:       true,
				ImportStateId:     env.Domain + "/" + entry,
				ImportStateVerify: true,
			},
		},
	})
}
