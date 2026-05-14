package provider

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"mxroute": providerserver.NewProtocol6WithError(New("test")()),
}

type testEnv struct {
	Server, Username, APIKey, Domain string
}

func testAccPreCheck(t *testing.T, requireDomain bool) testEnv {
	t.Helper()
	env := testEnv{
		Server:   os.Getenv("MXROUTE_SERVER"),
		Username: os.Getenv("MXROUTE_USERNAME"),
		APIKey:   os.Getenv("MXROUTE_APIKEY"),
		Domain:   os.Getenv("MXROUTE_TEST_DOMAIN"),
	}
	if env.Server == "" {
		t.Skip("MXROUTE_SERVER must be set")
	}
	if env.Username == "" {
		t.Skip("MXROUTE_USERNAME must be set")
	}
	if env.APIKey == "" {
		t.Skip("MXROUTE_APIKEY must be set")
	}
	if requireDomain && env.Domain == "" {
		t.Skip("MXROUTE_TEST_DOMAIN must be set")
	}
	return env
}

func testAccProviderBlock(env testEnv) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %q
  username = %q
  apikey   = %q
}
`, env.Server, env.Username, env.APIKey)
}

func testAccDomainFixture(env testEnv, mailHosting bool) string {
	return testAccProviderBlock(env) + fmt.Sprintf(`
resource "mxroute_domain" "test" {
  name         = %q
  mail_hosting = %t
}
`, env.Domain, mailHosting)
}
