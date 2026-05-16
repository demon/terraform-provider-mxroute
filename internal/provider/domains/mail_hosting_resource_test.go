package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccMailHostingResource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	vars := func(enabled bool) config.Variables {
		return config.Variables{
			"domain":  config.StringVariable(domain),
			"enabled": config.BoolVariable(enabled),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_mail_hosting.tf"),
				ConfigVariables: vars(true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "enabled", "true"),
				),
			},
			{
				ConfigFile:                           config.StaticFile("testdata/resources/mxroute_mail_hosting.tf"),
				ConfigVariables:                      vars(true),
				ResourceName:                         "mxroute_mail_hosting.test",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        domain,
				ImportStateVerifyIdentifierAttribute: "domain",
			},
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_mail_hosting.tf"),
				ConfigVariables: vars(false),
				Check:           resource.TestCheckResourceAttr("mxroute_mail_hosting.test", "enabled", "false"),
			},
		},
	})
}
