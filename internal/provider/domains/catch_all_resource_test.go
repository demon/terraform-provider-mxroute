package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCatchAllResource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_catch_all_fail.tf"),
				ConfigVariables: config.Variables{
					"domain": config.StringVariable(domain),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "fail"),
					resource.TestCheckResourceAttrSet("mxroute_catch_all.test", "description"),
				),
			},
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_catch_all_address.tf"),
				ConfigVariables: config.Variables{
					"domain":  config.StringVariable(domain),
					"address": config.StringVariable("catchall@example.org"),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "address"),
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "address", "catchall@example.org"),
				),
			},
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_catch_all_address.tf"),
				ConfigVariables: config.Variables{
					"domain":  config.StringVariable(domain),
					"address": config.StringVariable("catchall@example.org"),
				},
				ResourceName:                         "mxroute_catch_all.test",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        domain,
				ImportStateVerifyIdentifierAttribute: "domain",
			},
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_catch_all_blackhole.tf"),
				ConfigVariables: config.Variables{
					"domain": config.StringVariable(domain),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_catch_all.test", "type", "blackhole"),
					resource.TestCheckNoResourceAttr("mxroute_catch_all.test", "address"),
				),
			},
		},
	})
}
