package reseller_test

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/config"
	tfacctest "github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccResellerPackageResource(t *testing.T) {
	_ = acctest.PreCheckReseller(t)

	name := tfacctest.RandomWithPrefix("tf-acc")

	createVars := config.Variables{
		"name":             config.StringVariable(name),
		"quota":            config.StringVariable("5"),
		"domains":          config.StringVariable("3"),
		"email_accounts":   config.StringVariable("50"),
		"email_forwarders": config.StringVariable("100"),
		"domain_pointers":  config.StringVariable("unlimited"),
	}

	updateVars := config.Variables{
		"name":             config.StringVariable(name),
		"quota":            config.StringVariable("10"),
		"domains":          config.StringVariable("unlimited"),
		"email_accounts":   config.StringVariable("75"),
		"email_forwarders": config.StringVariable("100"),
		"domain_pointers":  config.StringVariable("unlimited"),
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		PreCheck:                 func() { acctest.PreCheck(t) },
		Steps: []resource.TestStep{
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_reseller_package.tf"),
				ConfigVariables: createVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "name", name),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "quota", "5"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domains", "3"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "email_accounts", "50"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domain_pointers", "unlimited"),
				),
			},
			{
				ConfigFile:      config.StaticFile("testdata/resources/mxroute_reseller_package.tf"),
				ConfigVariables: updateVars,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "quota", "10"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "domains", "unlimited"),
					resource.TestCheckResourceAttr("mxroute_reseller_package.test", "email_accounts", "75"),
				),
			},
			{
				ConfigFile:        config.StaticFile("testdata/resources/mxroute_reseller_package.tf"),
				ConfigVariables:   updateVars,
				ResourceName:      "mxroute_reseller_package.test",
				ImportState:       true,
				ImportStateId:     name,
				ImportStateVerify: true,
			},
		},
	})
}
