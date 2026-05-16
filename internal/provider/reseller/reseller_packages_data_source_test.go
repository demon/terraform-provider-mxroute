package reseller_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackagesDataSource(t *testing.T) {
	_ = acctest.PreCheckReseller(t)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile("testdata/datasources/mxroute_reseller_packages.tf"),
			Check:      resource.TestCheckResourceAttrSet("data.mxroute_reseller_packages.test", "packages.#"),
		}},
	})
}
