package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDNSDataSource(t *testing.T) {
	domain := acctest.GetTestDomain(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile(`testdata/datasources/mxroute_dns.tf`),
			ConfigVariables: config.Variables{
				"domain": config.StringVariable(domain),
			},
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_dns.test", "domain", domain),
				resource.TestCheckResourceAttrSet("data.mxroute_dns.test", "mx_records.#"),
				resource.TestCheckResourceAttrSet("data.mxroute_dns.test", "spf.value"),
			),
		}},
	})
}
