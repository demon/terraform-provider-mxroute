package reseller_test

import (
	"fmt"
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerUserResource(t *testing.T) {
	_ = acctest.PreCheckReseller(t)

	pkgA := tfacctest.RandomWithPrefix("tf-acc")
	pkgB := tfacctest.RandomWithPrefix("tf-acc")
	username := fmt.Sprintf("tfa%06d", tfacctest.RandIntRange(0, 999999))

	vars := func(activePkg, password string, suspended bool) config.Variables {
		return config.Variables{
			"package_a":      config.StringVariable(pkgA),
			"package_b":      config.StringVariable(pkgB),
			"username":       config.StringVariable(username),
			"password":       config.StringVariable(password),
			"active_package": config.StringVariable(activePkg),
			"suspended":      config.BoolVariable(suspended),
		}
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_reseller_user.tf"),
				ConfigVariables: vars(pkgA, "InitialP4ss!", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "username", username),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "email", username+"@example.com"),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "package", pkgA),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "suspended", "false"),
					resource.TestCheckResourceAttrSet("mxroute_reseller_user.test", "domain"),
				),
			},
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_reseller_user.tf"),
				ConfigVariables: vars(pkgB, "RotatedP4ss!", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "package", pkgB),
					resource.TestCheckResourceAttr("mxroute_reseller_user.test", "suspended", "true"),
				),
			},
			{
				ConfigFile:              config.StaticFile("testdata/resources/mxroute_reseller_user.tf"),
				ConfigVariables:         vars(pkgB, "RotatedP4ss!", true),
				ResourceName:            "mxroute_reseller_user.test",
				ImportState:             true,
				ImportStateId:           username,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
		},
	})
}
