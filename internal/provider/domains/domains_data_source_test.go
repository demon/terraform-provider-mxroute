package domains_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDomainsDataSource(t *testing.T) {
	env := acctest.PreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + `
data "mxroute_domains" "test" {}
`,
			Check: resource.TestCheckResourceAttrSet("data.mxroute_domains.test", "domains.#"),
		}},
	})
}
