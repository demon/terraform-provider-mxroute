package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwarderResource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	alias := tfacctest.RandomWithPrefix("tf-acc")

	vars := config.Variables{
		"domain": config.StringVariable(domain),
		"alias":  config.StringVariable(alias),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_email_forwarder.tf"),
				ConfigVariables: vars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "domain", domain),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "alias", alias),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "destinations.#", "1"),
					resource.TestCheckResourceAttr("mxroute_email_forwarder.test", "email", alias+"@"+domain),
				),
			},
			{
				ConfigFile:                           config.StaticFile("testdata/resources/mxroute_email_forwarder.tf"),
				ConfigVariables:                      vars,
				ResourceName:                         "mxroute_email_forwarder.test",
				ImportState:                          true,
				ImportStateId:                        domain + "/" + alias,
				ImportStateVerify:                    true,
				ImportStateVerifyIdentifierAttribute: "email",
			},
		},
	})
}
