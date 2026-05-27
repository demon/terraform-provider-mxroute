package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpamWhitelistEntryResource(t *testing.T) {
	t.Skip("Spam write endpoints are currently 500'ing. Skipping test...")
	domain := acctest.GetTestDomain(t)
	entry := "tf-acc-whitelist@trusted.test"

	vars := config.Variables{
		"domain": config.StringVariable(domain),
		"entry":  config.StringVariable(entry),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_spam_whitelist_entry.tf"),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_whitelist_entry.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_spam_whitelist_entry.test", "entry", entry),
				),
			},
			{
				ConfigFile:        config.StaticFile("testdata/resources/mxroute_spam_whitelist_entry.tf"),
				ConfigVariables:   vars,
				ResourceName:      "mxroute_spam_whitelist_entry.test",
				ImportState:       true,
				ImportStateId:     domain + "/" + entry,
				ImportStateVerify: true,
			},
		},
	})
}
