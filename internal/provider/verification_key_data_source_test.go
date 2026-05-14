package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccVerificationKeyDataSource(t *testing.T) {
	env := testAccPreCheck(t, false)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccProviderBlock(env) + `
data "mxroute_verification_key" "test" {}
`,
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_verification_key.test", "key"),
				resource.TestCheckResourceAttr("data.mxroute_verification_key.test", "record.type", "TXT"),
			),
		}},
	})
}
