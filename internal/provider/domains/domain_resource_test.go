package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainResource(t *testing.T) {
	newDomain := acctest.GetNewTestDomain(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_domain.tf"),
				ConfigVariables: config.Variables{
					"name": config.StringVariable(newDomain),
				},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain.test", "name", newDomain),
					resource.TestCheckResourceAttrSet("mxroute_domain.test", "ssl_enabled"),
				),
			},
			{
				ConfigFile: config.StaticFile("testdata/resources/mxroute_domain.tf"),
				ConfigVariables: config.Variables{
					"name": config.StringVariable(newDomain),
				},
				ResourceName:                         "mxroute_domain.test",
				ImportState:                          true,
				ImportStateVerify:                    true,
				ImportStateId:                        newDomain,
				ImportStateVerifyIdentifierAttribute: "name",
			},
		},
	})
}
