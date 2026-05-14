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
	Server, Username, APIKey, Domain, NewDomain string
}

func testAccPreCheck(t *testing.T, requiresDomain bool) testEnv {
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
	if env.Domain == "" && requiresDomain {
		t.Skip("MXROUTE_TEST_DOMAIN must be set")
	}

	return env
}

// testAccPreCheckDomainResource is used only by the mxroute_domain resource
// test, which manages its own dedicated domain (MXROUTE_NEW_TEST_DOMAIN) so it
// doesn't race against tests that reference the shared MXROUTE_TEST_DOMAIN.
func testAccPreCheckDomainResource(t *testing.T) testEnv {
	t.Helper()
	env := testAccPreCheck(t, false)
	if env.NewDomain == "" {
		t.Skip("MXROUTE_NEW_TEST_DOMAIN must be set")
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
