package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccSpamSettingsResource(t *testing.T) {
	t.Skip("Spam write endpoints are currently 500'ing. Skipping test...")
	domain := acctest.GetTestDomain(t)

	vars := func(score int) config.Variables {
		return config.Variables{
			"domain":     config.StringVariable(domain),
			"high_score": config.IntegerVariable(score),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_spam_settings.tf"),
				ConfigVariables: vars(8),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "high_score", "8"),
				),
			},
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_spam_settings.tf"),
				ConfigVariables: vars(15),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_spam_settings.test", "high_score", "15"),
				),
			},
			{
				ConfigFile:        config.StaticFile("testdata/resources/mxroute_spam_settings.tf"),
				ConfigVariables:   vars(15),
				ResourceName:      "mxroute_spam_settings.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}
