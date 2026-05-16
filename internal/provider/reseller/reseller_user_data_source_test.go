package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerUserDataSource(t *testing.T) {
	_ = acctest.PreCheckReseller(t)

	pkg := tfacctest.RandomWithPrefix("tf-acc")
	username := fmt.Sprintf("tfa%06d", tfacctest.RandIntRange(0, 999999))

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{{
			ConfigFile: config.StaticFile("testdata/datasources/mxroute_reseller_user.tf"),
			ConfigVariables: config.Variables{
				"package_name": config.StringVariable(pkg),
				"username":     config.StringVariable(username),
			},
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "username", username),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "email", username+"@example.com"),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "package", pkg),
				resource.TestCheckResourceAttr("data.mxroute_reseller_user.test", "suspended", "false"),
				resource.TestCheckResourceAttrSet("data.mxroute_reseller_user.test", "domain"),
			),
		}},
	})
}
