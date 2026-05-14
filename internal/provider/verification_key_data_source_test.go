package provider

import (
	"testing"

	"github.com/demon/terraform-provider-mxroute/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccVerificationKeyDataSource(t *testing.T) {
	env := acctest.PreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: acctest.ProviderBlock(env) + `
data "mxroute_verification_key" "test" {}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_verification_key.test", "key"),
				resource.TestCheckResourceAttr("data.mxroute_verification_key.test", "record.type", "TXT"),
			),
		}},
	})
}
