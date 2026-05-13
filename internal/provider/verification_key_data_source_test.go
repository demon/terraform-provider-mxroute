package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccVerificationKeyDataSource(t *testing.T) {
	server := os.Getenv("MXROUTE_SERVER")
	username := os.Getenv("MXROUTE_USERNAME")
	apikey := os.Getenv("MXROUTE_APIKEY")

	if server == "" || username == "" || apikey == "" {
		t.Skip("set MXROUTE_SERVER, MXROUTE_USERNAME, MXROUTE_APIKEY to run")
	}

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
provider "mxroute" {
  server   = %q
  username = %q
  apikey   = %q
}

data "mxroute_verification_key" "test" {}
`, server, username, apikey),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttrSet("data.mxroute_verification_key.test", "key"),
				resource.TestCheckResourceAttr("data.mxroute_verification_key.test", "record.type", "TXT"),
			),
		}},
	})
}
