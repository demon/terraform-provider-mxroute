package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainPointerResource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	pointer := tfacctest.RandomWithPrefix("tf-acc") + ".test"

	vars := config.Variables{
		"domain":  config.StringVariable(domain),
		"pointer": config.StringVariable(pointer),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_domain_pointer.tf"),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "pointer", pointer),
					resource.TestCheckResourceAttr("mxroute_domain_pointer.test", "alias", "true"),
				),
			},
			{
				ConfigFile:                           config.StaticFile("testdata/resources/mxroute_domain_pointer.tf"),
				ConfigVariables:                      vars,
				ResourceName:                         "mxroute_domain_pointer.test",
				ImportState:                          true,
				ImportStateId:                        domain + "/" + pointer,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "pointer",
			},
		},
	})
}
