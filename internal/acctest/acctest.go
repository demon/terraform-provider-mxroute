package acctest

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

type Env struct {
	Server, Username, APIKey, Domain, NewDomain string
}

// PreCheck loads MXRoute credentials and test-domain env vars, skipping the
// test if any are missing. When requiresDomain is true the shared
// MXROUTE_TEST_DOMAIN must be set.
func PreCheck(t *testing.T, requiresDomain bool) Env {
	t.Helper()
	env := Env{
		Server:    os.Getenv("MXROUTE_SERVER"),
		Username:  os.Getenv("MXROUTE_USERNAME"),
		APIKey:    os.Getenv("MXROUTE_APIKEY"),
		Domain:    os.Getenv("MXROUTE_TEST_DOMAIN"),
		NewDomain: os.Getenv("MXROUTE_NEW_TEST_DOMAIN"),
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

// PreCheckReseller loads reseller-scoped MXRoute credentials and skips the
// test if any are missing. Reseller acceptance tests run against a separate
// account from the standard ones, so they read MXROUTE_RESELLER_* env vars.
func PreCheckReseller(t *testing.T) Env {
	t.Helper()
	env := Env{
		Server:   os.Getenv("MXROUTE_RESELLER_SERVER"),
		Username: os.Getenv("MXROUTE_RESELLER_USERNAME"),
		APIKey:   os.Getenv("MXROUTE_RESELLER_APIKEY"),
	}
	if env.Server == "" {
		t.Skip("MXROUTE_RESELLER_SERVER must be set")
	}
	if env.Username == "" {
		t.Skip("MXROUTE_RESELLER_USERNAME must be set")
	}
	if env.APIKey == "" {
		t.Skip("MXROUTE_RESELLER_APIKEY must be set")
	}
	return env
}

// PreCheckDomainResource is used by the mxroute_domain resource test, which
// manages its own dedicated domain (MXROUTE_NEW_TEST_DOMAIN) so it doesn't
// race against tests that reference the shared MXROUTE_TEST_DOMAIN.
func PreCheckDomainResource(t *testing.T) Env {
	t.Helper()
	env := PreCheck(t, false)
	if env.NewDomain == "" {
		t.Skip("MXROUTE_NEW_TEST_DOMAIN must be set")
	}
	return env
}

func ProviderBlock(env Env) string {
	return fmt.Sprintf(`
provider "mxroute" {
  server   = %q
  username = %q
  apikey   = %q
}
`, env.Server, env.Username, env.APIKey)
}

func ProtoV6ProviderFactories(p provider.Provider) map[string]func() (tfprotov6.ProviderServer, error) {
	return map[string]func() (tfprotov6.ProviderServer, error){
		"mxroute": providerserver.NewProtocol6WithError(p),
	}
}
