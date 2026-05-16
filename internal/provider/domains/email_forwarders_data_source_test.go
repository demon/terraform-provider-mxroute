package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccEmailForwardersDataSource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile("testdata/datasources/mxroute_email_forwarders.tf"),
			ConfigVariables: config.Variables{
				"domain": config.StringVariable(domain),
			},
			Check: resource.TestCheckResourceAttrSet("data.mxroute_email_forwarders.test", "forwarders.#"),
		}},
	})
}
