package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDNSDataSource(t *testing.T) {
	env := testAccPreCheck(t, true)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: testAccProviderBlock(env) + fmt.Sprintf(`
data "mxroute_dns" "test" {
  domain = %q
}
`, env.Domain),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr("data.mxroute_dns.test", "domain", env.Domain),
				resource.TestCheckResourceAttrSet("data.mxroute_dns.test", "mx_records.#"),
				resource.TestCheckResourceAttrSet("data.mxroute_dns.test", "spf.value"),
			),
		}},
	})
}
