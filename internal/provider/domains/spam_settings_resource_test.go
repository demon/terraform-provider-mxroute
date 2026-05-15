package domains_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpamSettingsResource(t *testing.T) {
	env := acctest.PreCheck(t, true)

	configFor := func(score int) string {
		return acctest.ProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_spam_settings" "test" {
  domain     = %q
  high_score = %d
}
`, env.Domain, score)
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: configFor(8),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "domain", env.Domain),
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "high_score", "8"),
				),
			},
			{
				Config: configFor(15),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "high_score", "15"),
				),
			},
			{
				ResourceName:      "mxroute_spam_settings.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
